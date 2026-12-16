package traffic

import (
	"bytes"
	"strings"
	"testing"

	log "github.com/sirupsen/logrus"
)

func TestQuietProxyFormatter(t *testing.T) {
	const stack = "\ngoroutine 65216 [running]:\nruntime/debug.Stack()"
	for _, tc := range []struct {
		name, msg string
		quiet     bool
	}{
		{"cancelled request", `Get "https://target.test/a": context canceled` + stack, true},
		{"deadline keeps its stack", `Get "https://target.test/a": context deadline exceeded` + stack, false},
		{"other error keeps its stack", "unexpected EOF" + stack, false},
		{"cancel named elsewhere", `Get "https://target.test/context canceled": EOF` + stack, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			logger := log.New()
			logger.SetOutput(&out)
			logger.SetFormatter(quietProxyFormatter{&log.TextFormatter{DisableColors: true}})
			logger.WithField("method", "GET").Error(tc.msg)
			got := out.String()
			if strings.Contains(got, "goroutine") == tc.quiet || strings.Contains(got, "level=info") != tc.quiet {
				t.Fatalf("quiet=%v, output:\n%s", tc.quiet, got)
			}
			if !strings.Contains(got, "target.test") && tc.msg[0] == 'G' {
				t.Fatalf("the error line was lost:\n%s", got)
			}
		})
	}
}
