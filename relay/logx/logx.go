// Package logx is a tiny leveled key=value logger.
//
// Timestamps are written in the process's local time zone. Set TZ in the
// node's environment file to control it.
package logx

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

// Layout is the timestamp layout used for every line.
const Layout = "2006-01-02 15:04:05.000"

// Logger writes one line per call.
type Logger struct {
	mu  sync.Mutex
	w   io.Writer
	now func() time.Time
}

// New returns a Logger writing to w. now is usually time.Now.
func New(w io.Writer, now func() time.Time) *Logger {
	return &Logger{w: w, now: now}
}

// Info logs at INFO level.
func (l *Logger) Info(msg string, kv ...any) { l.log("INFO", msg, kv) }

// Warn logs at WARN level.
func (l *Logger) Warn(msg string, kv ...any) { l.log("WARN", msg, kv) }

// Error logs at ERROR level.
func (l *Logger) Error(msg string, kv ...any) { l.log("ERROR", msg, kv) }

func (l *Logger) log(level, msg string, kv []any) {
	var b strings.Builder
	b.WriteString(l.now().Format(Layout))
	b.WriteByte(' ')
	fmt.Fprintf(&b, "%-5s ", level)
	b.WriteString(msg)
	for i := 0; i+1 < len(kv); i += 2 {
		fmt.Fprintf(&b, " %v=%v", kv[i], quote(kv[i+1]))
	}
	if len(kv)%2 == 1 {
		fmt.Fprintf(&b, " EXTRA=%v", quote(kv[len(kv)-1]))
	}
	b.WriteByte('\n')

	l.mu.Lock()
	defer l.mu.Unlock()
	_, _ = io.WriteString(l.w, b.String())
}

func quote(v any) string {
	s := fmt.Sprint(v)
	if strings.ContainsAny(s, " \t\"=") {
		return fmt.Sprintf("%q", s)
	}
	return s
}
