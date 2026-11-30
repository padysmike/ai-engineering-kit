package main

import (
	"fmt"
	"io"
	"strings"
	"sync"
	"time"
)

type eventLog struct {
	out     io.Writer
	short   bool
	paint   painter
	now     func() time.Time
	mu      sync.Mutex
	lastDay string
}

func newEventLog(out io.Writer, short bool) *eventLog {
	return &eventLog{out: out, short: short, paint: newPainter(out), now: time.Now}
}

func (l *eventLog) requested(tool, branch string, who caller) {
	if l.short {
		l.line(tool, branch, who, l.paint.dim("requested"))
		return
	}
	logf(l.out, "request tool=%s branch=%s caller=%q client=%q agent=%q", tool, branch, who.name, who.client, who.userAgent)
}

// rejected quotes the branch because it may be an unchecked name, which could
// carry terminal escape codes.
func (l *eventLog) rejected(tool, branch string, who caller, reason string) {
	if l.short {
		l.line(tool, fmt.Sprintf("%q", branch), who, l.paint.red("REJECTED")+"  "+reason)
		return
	}
	logf(l.out, "rejected tool=%s caller=%q client=%q branch=%q", tool, who.name, who.client, branch)
}

func (l *eventLog) finished(tool, branch string, who caller, code int, took time.Duration) {
	if l.short {
		l.line(tool, branch, who, l.verdict(code)+"  "+took.Round(time.Second).String())
		return
	}
	logf(l.out, "finished tool=%s branch=%s caller=%q exit=%d took=%s", tool, branch, who.name, code, took.Round(time.Millisecond))
}

func (l *eventLog) verdict(code int) string {
	switch code {
	case exitPassed:
		return l.paint.green("PASSED")
	case exitBlocked:
		return l.paint.red("BLOCKED")
	case exitNeedsApproval:
		return l.paint.yellow("NEEDS APPROVAL")
	default:
		return l.paint.red("ERROR")
	}
}

func (l *eventLog) line(tool, branch string, who caller, outcome string) {
	if l.out == nil {
		return
	}
	fields := []string{tool, branch, outcome}
	if who.name != defaultCaller && who.name != stdioCaller {
		fields = append(fields, "caller="+who.name)
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	at := l.now()
	l.startDay(at)
	say(l.out, "%s  %s\n", at.Format(time.TimeOnly), strings.Join(fields, "  "))
}

func (l *eventLog) startDay(at time.Time) {
	day := at.Format(time.DateOnly)
	if day == l.lastDay {
		return
	}
	l.lastDay = day
	say(l.out, "%s\n", l.paint.dim("— "+day+" —"))
}
