package sandbox

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMCPCaptureCAOnlyWhileCaptured(t *testing.T) {
	b := &DockerBackend{cfg: DockerConfig{AuditRoot: t.TempDir(), CaptureUpstream: "artex:8788"}}
	tc := &taskContainers{taskID: "7", capture: true}
	path := filepath.Join(b.localCaptureDir("7"), captureCAFile)
	if _, err := b.mcpCaptureCA(tc); err == nil {
		t.Fatal("a captured task without a CA file must fail, not browse untrusted")
	}
	good, key := testCert(t, true)
	if err := b.writeCaptureCA("7", good); err != nil {
		t.Fatal(err)
	}
	if got, err := b.mcpCaptureCA(tc); err != nil || got != good {
		t.Fatalf("mcpCaptureCA = %q, %v", got, err)
	}
	tc.capture = false
	if got, err := b.mcpCaptureCA(tc); err != nil || got != "" {
		t.Fatalf("a CA left from an earlier capture was used: %q, %v", got, err)
	}
	tc.capture = true
	for name, content := range map[string]string{
		"private key": good + key,
		"no pem":      "hello",
		"too large":   strings.Repeat(good, 1+MaxCaptureCAPEMBytes/len(good)),
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := b.mcpCaptureCA(tc); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	target := filepath.Join(t.TempDir(), "elsewhere.pem")
	if err := os.WriteFile(target, []byte(good), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Skip(err)
	}
	if _, err := b.mcpCaptureCA(tc); err == nil {
		t.Fatal("a symlinked CA was accepted")
	}
}
