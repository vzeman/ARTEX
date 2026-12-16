package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Autumn-27/artex/agent"
	"github.com/Autumn-27/artex/db"
)

func TestConnectionConfirmsProfileTimeout(t *testing.T) {
	endpoint, _, _ := keyRecorder(t)
	s := &Server{allowLoopbackModels: true}
	for _, tc := range []struct{ input, want int }{{600, 600}, {0, 0}, {-1, -1}, {90000, 86400}} {
		resp := postJSON(t, s.testLLM, "/api/llm/test", map[string]any{
			"provider": "anthropic", "model": "m", "base_url": endpoint.URL, "api_key": "test",
			"streaming": false, "request_timeout_seconds": tc.input,
		})
		if resp["ok"] != true || resp["request_timeout_seconds"] != float64(tc.want) {
			t.Errorf("test timeout %d: want confirmation of %d, got %v", tc.input, tc.want, resp)
		}
	}
}

func TestConnectionRetestsSavedTimeout(t *testing.T) {
	m, s := runtimeGuardServer(t)
	s.allowLoopbackModels = true
	endpoint, hits, _ := keyRecorder(t)
	id, err := m.pg.SaveProfile(&db.LLMProfile{
		Name: "saved timeout", Format: "anthropic", Model: "m", BaseURL: endpoint.URL,
		APIKey: "test", RequestTimeoutSeconds: 90,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = m.pg.Exec("DELETE FROM llm_profiles WHERE id=$1", id) })
	body := map[string]any{"profile_id": id, "request_timeout_seconds": 600}
	test := func() map[string]any { return postJSON(t, s.testLLM, "/api/llm/test", body) }
	if r := test(); r["ok"] != true || r["request_timeout_seconds"] != float64(600) {
		t.Fatalf("draft test: %v", r)
	}
	delete(body, "request_timeout_seconds")
	if r := test(); r["ok"] != true || r["request_timeout_seconds"] != float64(90) {
		t.Fatalf("saved test: %v", r)
	}
	body["profile_id"] = -1
	if r := test(); r["ok"] != false || hits.Load() != 2 {
		t.Fatal("a missing profile must fail without a request")
	}
}

func TestGlobalProfileReloadKeepsNewerTimeout(t *testing.T) {
	_, s := runtimeGuardServer(t)
	old := agent.ConfigFrom("openai", "example", "https://model.example/v1", "test", "")
	old.RequestTimeout = -time.Second
	newer := old
	newer.RequestTimeout = 90 * time.Second

	// Pause the first reload after reading its snapshot. Without serialization,
	// the second reload can finish first and the older settings win.
	done := make(chan struct{})
	var secondErr error
	_, _, firstErr := s.reloadLLM(func() (agent.Config, bool) {
		go func() {
			defer close(done)
			_, _, secondErr = s.reloadLLM(func() (agent.Config, bool) { return newer, true })
		}()
		select {
		case <-done:
		case <-time.After(200 * time.Millisecond):
		}
		return old, true
	})
	<-done
	if firstErr != nil || secondErr != nil {
		t.Fatalf("reload errors: %v, %v", firstErr, secondErr)
	}
	if cfg, ok := s.currentLLMConfig(); !ok || cfg.RequestTimeout != 90*time.Second {
		t.Fatalf("global timeout = %s, want 90s", cfg.RequestTimeout)
	}
}

func TestProfileChatCacheRejectsLateBuild(t *testing.T) {
	s := &Server{}
	s.invalidateProfileAgents()
	before := s.provCacheGen
	stale, fresh := new(agent.ChatAgent), new(agent.ChatAgent)
	s.invalidateProfileAgents() // save completes while the old chat is being built
	s.publishProfileChat(1, before, stale)
	if s.profChatAgents[1] != nil {
		t.Fatal("a late build repopulated the cache after a profile save")
	}
	s.publishProfileChat(1, s.provCacheGen, fresh)
	if got := s.publishProfileChat(1, before, stale); got != fresh || s.profChatAgents[1] != fresh {
		t.Fatal("a late build displaced the current chat")
	}
}

func TestConfigFromProfileRequestTimeout(t *testing.T) {
	t.Setenv("ARTEX_LLM_RESPONSE_HEADER_TIMEOUT", "45s")
	cases := []struct {
		seconds    int
		want       time.Duration
		wantHeader time.Duration
	}{
		{0, 0, 45 * time.Second},
		{600, 10 * time.Minute, 10 * time.Minute},
		{-1, -time.Second, 0},
		{int(^uint(0) >> 1), 24 * time.Hour, 24 * time.Hour},
		{db.MaxLLMRequestTimeoutSeconds, 24 * time.Hour, 24 * time.Hour},
	}
	for _, tc := range cases {
		cfg, ok := configFromProfile(&db.LLMProfile{
			Name: "p", Format: "openai", Model: "m", BaseURL: "http://127.0.0.1:1/v1", APIKey: "k",
			RequestTimeoutSeconds: tc.seconds,
		})
		if !ok {
			t.Fatalf("seconds=%d: configFromProfile not ok", tc.seconds)
		}
		if cfg.RequestTimeout != tc.want {
			t.Fatalf("seconds=%d: RequestTimeout=%v want %v", tc.seconds, cfg.RequestTimeout, tc.want)
		}
		guarded := (&Server{}).guardModelConfig(cfg)
		tr := guarded.HTTPTransport.(*guardedModelTransport)
		if got := tr.base.ResponseHeaderTimeout; got != tc.wantHeader {
			t.Fatalf("seconds=%d: ResponseHeaderTimeout=%v want %v", tc.seconds, got, tc.wantHeader)
		}
	}
}

func TestProfileTimeoutDefaults(t *testing.T) {
	if got := profileTimeoutSeconds(nil, nil); got != 0 {
		t.Fatalf("new profile timeout = %d, want 0", got)
	}
	stored := &db.LLMProfile{RequestTimeoutSeconds: 90}
	zero := 0
	if got := profileTimeoutSeconds(&zero, stored); got != 0 {
		t.Fatalf("explicit inheritance = %d, want 0", got)
	}
	if got := profileTimeoutSeconds(nil, &db.LLMProfile{}); got != 0 {
		t.Fatalf("legacy profile timeout = %d, want 0", got)
	}
}

func TestProfileSaveRequestTimeoutPreservedAndClamped(t *testing.T) {
	m, s := runtimeGuardServer(t)
	s.allowLoopbackModels = true
	fake := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(fake.Close)
	base := fake.URL + "/v1"
	name := fmt.Sprintf("t-req-timeout-%d", time.Now().UnixNano())
	id, err := m.pg.SaveProfile(&db.LLMProfile{
		Name: name, Format: "openai", Model: "probe-model",
		BaseURL: base, APIKey: "test-key", RequestTimeoutSeconds: 90,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = m.pg.Exec(`DELETE FROM llm_profiles WHERE id=$1`, id) })

	form := map[string]any{"id": id, "name": name, "format": "openai", "model": "probe-model", "base_url": base}
	checkSave := func(want int) {
		t.Helper()
		rec := saveProfileRequest(s, form)
		if rec.Code != http.StatusOK {
			t.Fatalf("save status=%d body=%s", rec.Code, rec.Body)
		}
		var saved struct {
			ID      int64 `json:"id"`
			Timeout *int  `json:"request_timeout_seconds"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil || saved.ID != id || saved.Timeout == nil || *saved.Timeout != want {
			t.Fatalf("expected acknowledgment of %d seconds, got %s", want, rec.Body)
		}
		if p, err := m.pg.ProfileByID(id); err != nil || p == nil || p.RequestTimeoutSeconds != want {
			t.Fatalf("expected %d seconds in storage, err=%v", want, err)
		}
	}
	checkSave(90) // omitted
	form["request_timeout_seconds"] = 600
	checkSave(600)
	form["request_timeout_seconds"] = -5
	checkSave(-1) // clamped
	form["request_timeout_seconds"] = 0
	checkSave(0) // explicitly restore inheritance
}
