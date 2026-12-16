package sandbox

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type dockerReply func(*http.Request) (*http.Response, error)

func (f dockerReply) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func dockerJSON(code int, body string) *http.Response {
	return &http.Response{StatusCode: code, Header: http.Header{}, Body: io.NopCloser(strings.NewReader(body))}
}

func TestEnsureNetworkExplainsExhaustedAddressPools(t *testing.T) {
	for _, tc := range []struct {
		message string
		hint    bool
	}{
		{"all predefined address pools have been fully subnetted", true},
		{"could not find an available, non-overlapping IPv4 address pool among the defaults to assign to the network", true},
		{"invalid network name", false},
	} {
		b := NewDockerBackend(DockerConfig{})
		b.http = &http.Client{Transport: dockerReply(func(r *http.Request) (*http.Response, error) {
			if r.Method == http.MethodGet {
				return dockerJSON(http.StatusNotFound, `{"message":"not found"}`), nil
			}
			return dockerJSON(http.StatusBadRequest, `{"message":"`+tc.message+`"}`), nil
		})}
		err := b.ensureNetwork(context.Background(), "artex-task-1", true, "1")
		if err == nil || !strings.Contains(err.Error(), tc.message) || strings.Contains(err.Error(), "docker network prune") != tc.hint {
			t.Errorf("%s: hint=%v, error %v", tc.message, tc.hint, err)
		}
	}
}
