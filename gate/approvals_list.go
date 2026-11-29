package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"
)

// maxListedFiles is how many file names a group shows before it shows a count.
const maxListedFiles = 4

// maxDone is how many decided requests `gate approvals --all` shows.
const maxDone = 10

const indent = "      "

// stateMarks pairs each state with the mark and the color it is shown in.
var stateMarks = map[string]struct {
	mark  string
	color func(painter, string) string
}{
	statePending:    {"●", painter.yellow},
	stateApproved:   {"✓", painter.green},
	stateDenied:     {"✗", painter.red},
	stateSuperseded: {"–", painter.dim},
}

// describe prints the record on one plain line with its files below it.
func (r approvalRecord) describe() string {
	lines := []string{fmt.Sprintf("%s @%s  %s  [%s]", r.label(), short(r.SHA), r.State, strings.Join(r.Kinds, ", "))}
	if r.Reason != "" {
		lines = append(lines, "reason: "+r.Reason)
	}
	lines = append(lines, groupFiles(r.Files)...)
	return strings.Join(lines, "\n    ")
}

func (r approvalRecord) label() string {
	if r.PR != 0 {
		return fmt.Sprintf("%s (PR #%d)", r.Branch, r.PR)
	}
	return r.Branch
}

// pinnedRef is what to type to decide exactly this request.
func (r approvalRecord) pinnedRef() string {
	if r.PR != 0 {
		return fmt.Sprintf("%d@%s", r.PR, short(r.SHA))
	}
	return r.Branch + "@" + short(r.SHA)
}

func groupFiles(files []string) []string {
	groups := map[string][]string{}
	for _, f := range files {
		dir := ""
		if i := strings.Index(f, "/"); i >= 0 {
			dir = f[:i+1]
		}
		groups[dir] = append(groups[dir], f)
	}
	dirs := make([]string, 0, len(groups))
	for dir := range groups {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	lines := make([]string, 0, len(dirs))
	for _, dir := range dirs {
		paths := groups[dir]
		line := strings.Join(paths, ", ")
		if dir != "" && len(paths) > maxListedFiles {
			line = fmt.Sprintf("%s (%d files)", dir, len(paths))
		}
		lines = append(lines, line)
	}
	return lines
}

// listApprovals shows what waits for a decision first, with its files and the
// command to decide it, then, with all, the latest decisions one line each.
func listApprovals(store approvalStore, all bool, out io.Writer) int {
	records, err := store.list()
	if err != nil {
		say(out, "gate: %v\n", err)
		return exitError
	}
	if len(records) == 0 {
		say(out, "no approval requests\n")
		return exitPassed
	}
	pending, done := splitPending(records)
	if len(pending) == 0 && !all {
		say(out, "no pending approval requests (%d decided; list them with --all)\n", len(done))
		return exitPassed
	}
	l := lister{out: out, p: newPainter(out), width: labelWidth(records), now: time.Now()}
	l.pending(pending)
	if all {
		l.done(done)
	} else if len(done) > 0 {
		say(out, "%s\n", l.p.dim(fmt.Sprintf("%d decided: gate approvals --all", len(done))))
	}
	return exitPassed
}

func splitPending(records []approvalRecord) (pending, done []approvalRecord) {
	for _, rec := range records {
		if rec.State == statePending {
			pending = append(pending, rec)
		} else {
			done = append(done, rec)
		}
	}
	sort.SliceStable(done, func(i, j int) bool { return done[i].decidedOrRequested().After(done[j].decidedOrRequested()) })
	return pending, done
}

func (r approvalRecord) decidedOrRequested() time.Time {
	if !r.DecidedAt.IsZero() {
		return r.DecidedAt
	}
	return r.RequestedAt
}

func labelWidth(records []approvalRecord) int {
	width := 0
	for _, rec := range records {
		width = max(width, len(rec.label()))
	}
	return width
}

type lister struct {
	out   io.Writer
	p     painter
	width int
	now   time.Time
}

func (l lister) pending(records []approvalRecord) {
	if len(records) == 0 {
		say(l.out, "%s\n\n", l.p.bold("Waiting for you: none"))
		return
	}
	say(l.out, "%s\n", l.p.bold(fmt.Sprintf("Waiting for you (%d)", len(records))))
	for _, rec := range records {
		l.row(rec, rec.RequestedAt)
		for _, line := range groupFiles(rec.Files) {
			say(l.out, "%s%s\n", indent, line)
		}
		say(l.out, "%s%s\n", indent, l.p.dim("approve: gate approve "+rec.pinnedRef()))
	}
	say(l.out, "%s\n\n", l.p.dim(`  deny any of them: gate deny <PR>@<commit> --reason "..."`))
}

func (l lister) done(records []approvalRecord) {
	if len(records) == 0 {
		return
	}
	say(l.out, "%s\n", l.p.bold("Done"))
	for i, rec := range records {
		if i == maxDone {
			say(l.out, "%s%s\n", indent, l.p.dim(fmt.Sprintf("and %d older", len(records)-maxDone)))
			return
		}
		l.row(rec, rec.decidedOrRequested())
		if rec.Reason != "" {
			say(l.out, "%s%s\n", indent, "reason: "+rec.Reason)
		}
	}
}

// row prints one request: mark, state, branch, commit, kinds and age.
func (l lister) row(rec approvalRecord, at time.Time) {
	m, known := stateMarks[rec.State]
	if !known {
		m = stateMarks[stateSuperseded]
	}
	state := m.color(l.p, fmt.Sprintf("%s %-10s", m.mark, rec.State))
	when := ago(l.now, at)
	if rec.DecidedBy != "" {
		when += " by " + rec.DecidedBy
	}
	say(l.out, "  %s  %-*s  %s  %-10s %s\n", state, l.width, rec.label(), short(rec.SHA), strings.Join(rec.Kinds, ", "), l.p.dim(when))
}

func ago(now, at time.Time) string {
	if at.IsZero() {
		return ""
	}
	d := now.Sub(at)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}

// terminalConfirm asks on the terminal, or returns nil when stdin is not one,
// so that scripts still decide without a prompt.
func terminalConfirm(out io.Writer) confirmer {
	st, err := os.Stdin.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return nil
	}
	in := bufio.NewReader(os.Stdin)
	return func(rec approvalRecord, state string) bool {
		verb := map[string]string{stateApproved: "approve", stateDenied: "deny"}[state]
		say(out, "%s %s\n    %s\n%s [y/N] ", verb, rec.describe(), "commit "+rec.SHA, "Is this the commit you reviewed?")
		answer, _ := in.ReadString('\n')
		answer = strings.ToLower(strings.TrimSpace(answer))
		return answer == "y" || answer == "yes"
	}
}
