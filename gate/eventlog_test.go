package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

const escapeCode = "\x1b["

func shortLogAt(out *strings.Builder, at *time.Time) *eventLog {
	events := newEventLog(out, true)
	events.now = func() time.Time { return *at }
	return events
}

func morning() time.Time {
	return time.Date(2026, 11, 30, 9, 29, 44, 0, time.FixedZone("test", 3600))
}

func TestEventLogFinished(t *testing.T) {
	cases := []struct {
		name string
		code int
		want string
	}{
		{name: "WHEN the run passes THEN the line says PASSED", code: exitPassed, want: "PASSED"},
		{name: "WHEN the run is blocked THEN the line says BLOCKED", code: exitBlocked, want: "BLOCKED"},
		{name: "WHEN the run needs a human THEN the line says NEEDS APPROVAL", code: exitNeedsApproval, want: "NEEDS APPROVAL"},
		{name: "WHEN the run fails to run THEN the line says ERROR", code: exitError, want: "ERROR"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out strings.Builder
			at := morning()
			events := shortLogAt(&out, &at)

			events.finished("gate_check", "ticket-1", caller{name: defaultCaller}, tc.code, 3*time.Minute+56317*time.Millisecond)

			want := "— 2026-11-30 —\n09:29:44  gate_check  ticket-1  " + tc.want + "  3m56s\n"
			if out.String() != want {
				t.Errorf("log = %q, want %q", out.String(), want)
			}
		})
	}
}

func TestEventLog_DayChanges_DateLinePrintedOncePerDay(t *testing.T) {
	var out strings.Builder
	at := morning()
	events := shortLogAt(&out, &at)
	who := caller{name: stdioCaller}

	events.requested("gate_check", "ticket-1", who)
	events.requested("gate_check", "ticket-2", who)
	at = at.AddDate(0, 0, 1)
	events.requested("gate_check", "ticket-3", who)

	want := "— 2026-11-30 —\n" +
		"09:29:44  gate_check  ticket-1  requested\n" +
		"09:29:44  gate_check  ticket-2  requested\n" +
		"— 2026-12-01 —\n" +
		"09:29:44  gate_check  ticket-3  requested\n"
	if out.String() != want {
		t.Errorf("log = %q, want %q", out.String(), want)
	}
}

func TestEventLog_NamedCaller_ShownWithoutClientAndAgent(t *testing.T) {
	var out strings.Builder
	at := morning()
	who := caller{name: "builder-1", client: "claude-code/2.1", userAgent: "aimebu/1.2"}

	shortLogAt(&out, &at).requested("gate_merge", "ticket-1", who)

	if !strings.HasSuffix(out.String(), "09:29:44  gate_merge  ticket-1  requested  caller=builder-1\n") {
		t.Errorf("log = %q", out.String())
	}
}

func TestEventLog_RejectedNameWithEscapeCode_Quoted(t *testing.T) {
	var out strings.Builder
	at := morning()

	shortLogAt(&out, &at).rejected("gate_check", "x\x1b[31m\ny", caller{name: defaultCaller}, "invalid branch name")

	want := `09:29:44  gate_check  "x\x1b[31m\ny"  REJECTED  invalid branch name` + "\n"
	if !strings.HasSuffix(out.String(), want) || strings.Contains(out.String(), escapeCode) {
		t.Errorf("log = %q", out.String())
	}
}

func TestEventLog_NoWriter_NothingLogged(t *testing.T) {
	events := newEventLog(nil, true)

	events.requested("gate_check", "ticket-1", caller{name: defaultCaller})
}

func TestEventLog_RegularFile_NoEscapeCodes(t *testing.T) {
	file, err := os.CreateTemp(t.TempDir(), "log")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	events := newEventLog(file, true)

	events.finished("gate_check", "ticket-1", caller{name: defaultCaller}, exitPassed, time.Second)

	logged, err := os.ReadFile(file.Name())
	if err != nil || !strings.Contains(string(logged), "PASSED") || strings.Contains(string(logged), escapeCode) {
		t.Errorf("log = %q, err = %v", logged, err)
	}
}

// The null device is a character device, as a terminal is, so it turns colors on.
func TestEventLogColors(t *testing.T) {
	cases := []struct {
		name    string
		noColor string
		code    int
		want    string
	}{
		{name: "WHEN the run passes on a terminal THEN PASSED is green", code: exitPassed, want: "\x1b[32mPASSED\x1b[0m"},
		{name: "WHEN the run is blocked on a terminal THEN BLOCKED is red", code: exitBlocked, want: "\x1b[1;31mBLOCKED\x1b[0m"},
		{name: "WHEN the run needs a human on a terminal THEN NEEDS APPROVAL is yellow", code: exitNeedsApproval, want: "\x1b[33mNEEDS APPROVAL\x1b[0m"},
		{name: "WHEN NO_COLOR is set THEN the result is plain", noColor: "1", code: exitPassed, want: "PASSED"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", tc.noColor)
			terminal, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = terminal.Close() }()

			got := newEventLog(terminal, true).verdict(tc.code)

			if got != tc.want {
				t.Errorf("verdict = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestParseMCPConfigLogFormat(t *testing.T) {
	cases := []struct {
		name      string
		args      []string
		wantShort bool
	}{
		{name: "WHEN -v is absent THEN the log is short", args: []string{"--host-checks"}, wantShort: true},
		{name: "WHEN -v is given THEN the log is detailed", args: []string{"--host-checks", "-v"}, wantShort: false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cfg, _, err := parseMCPConfig(tc.args)

			if err != nil || cfg.shortLog != tc.wantShort {
				t.Errorf("shortLog = %v, err = %v", cfg.shortLog, err)
			}
		})
	}
}

func TestMCP_ShortLog_RequestAndOutcomeOnOneLineEach(t *testing.T) {
	dir := newRepo(t)
	branchWith(t, dir, "ticket-1", func() { write(t, dir, "app/feature.go", "package main\n") })
	var logged strings.Builder
	cfg := testConfig(dir, false)
	cfg.log, cfg.shortLog = &logged, true

	if _, _, err := callTool(t, connect(t, cfg), "gate_check", "ticket-1"); err != nil {
		t.Fatal(err)
	}

	lines := strings.Split(strings.TrimSpace(logged.String()), "\n")
	if len(lines) != 3 ||
		!strings.HasSuffix(lines[1], "  gate_check  ticket-1  requested") ||
		!strings.Contains(lines[2], "  gate_check  ticket-1  PASSED  ") ||
		strings.Contains(logged.String(), "client=") || strings.Contains(logged.String(), escapeCode) {
		t.Errorf("log:\n%s", logged.String())
	}
}

func TestMCP_ShortLogInvalidBranch_OnlyRejectedLine(t *testing.T) {
	var logged strings.Builder
	cfg := testConfig(newRepo(t), false)
	cfg.log, cfg.shortLog = &logged, true

	if _, _, err := callTool(t, connect(t, cfg), "gate_check", "--upload-pack=x"); err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(logged.String(), `"--upload-pack=x"  REJECTED  invalid branch name`) || strings.Contains(logged.String(), "requested") {
		t.Errorf("log:\n%s", logged.String())
	}
}
