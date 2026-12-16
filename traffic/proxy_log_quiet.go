package traffic

import (
	"strings"
	"sync"

	log "github.com/sirupsen/logrus"
)

var quietProxyLogOnce sync.Once

// quietProxyLog stops go-mitmproxy from printing a goroutine stack for every
// request that was cancelled, for example when an intent is stopped. The library
// logs each unexpected error as "<error>\n<stack>" at error level; a cancelled
// request is not on its list of expected errors. The error itself is kept, on
// one line at info level, and every other entry is unchanged. Only
// go-mitmproxy uses logrus in this project.
func quietProxyLog() {
	quietProxyLogOnce.Do(func() {
		log.SetFormatter(quietProxyFormatter{log.StandardLogger().Formatter})
	})
}

type quietProxyFormatter struct{ log.Formatter }

func (f quietProxyFormatter) Format(e *log.Entry) ([]byte, error) {
	first, stack, multi := strings.Cut(e.Message, "\n")
	// The error text ends the first line. A deadline is left alone: it can be a
	// target that does not answer, which the operator may need to see in full.
	if e.Level != log.ErrorLevel || !multi || !strings.HasPrefix(stack, "goroutine ") ||
		!strings.HasSuffix(first, "context canceled") {
		return f.Formatter.Format(e)
	}
	short := *e
	short.Level, short.Message = log.InfoLevel, first
	return f.Formatter.Format(&short)
}
