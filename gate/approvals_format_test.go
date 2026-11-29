package main

import (
	"strings"
	"testing"
)

func TestGroupFiles(t *testing.T) {
	tests := []struct {
		name  string
		files []string
		want  []string
	}{
		{
			name:  "WHEN files sit in the root and in directories THEN each directory gets one line with full paths",
			files: []string{"Makefile", "app/a_test.go", "AGENTS.md", "app/b_test.go"},
			want:  []string{"Makefile, AGENTS.md", "app/a_test.go, app/b_test.go"},
		},
		{
			name:  "WHEN a directory holds more files than are listed THEN it shows their count",
			files: []string{"gate/a.go", "gate/b.go", "gate/c.go", "gate/d.go", "gate/e.go"},
			want:  []string{"gate/ (5 files)"},
		},
		{
			name:  "WHEN a path is nested THEN it is grouped by its top-level directory",
			files: []string{"skills/review/SKILL.md"},
			want:  []string{"skills/review/SKILL.md"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := groupFiles(tc.files)

			if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
				t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
			}
		})
	}
}

func TestListApprovals(t *testing.T) {
	tests := []struct {
		name     string
		all      bool
		want     []string
		dontWant []string
	}{
		{
			name:     "WHEN listing by default THEN only pending requests are shown",
			want:     []string{"ticket-2", "pending"},
			dontWant: []string{"ticket-1"},
		},
		{
			name: "WHEN listing with all THEN decided requests are shown too",
			all:  true,
			want: []string{"ticket-1", "approved", "ticket-2", "pending"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := approvalStore{dir: t.TempDir()}
			saveRecord(t, store, approvalRecord{Branch: "ticket-1", SHA: "1111111", State: stateApproved, Kinds: []string{kindTests}, Files: []string{"app/x_test.go"}})
			saveRecord(t, store, approvalRecord{Branch: "ticket-2", SHA: "2222222", State: statePending, Kinds: []string{kindProtected}, Files: []string{"Makefile"}})
			var out strings.Builder

			code := listApprovals(store, tc.all, &out)

			for _, w := range tc.want {
				if !strings.Contains(out.String(), w) {
					t.Errorf("exit %d, output lacks %q:\n%s", code, w, out.String())
				}
			}
			for _, w := range tc.dontWant {
				if strings.Contains(out.String(), w) {
					t.Errorf("output shows %q:\n%s", w, out.String())
				}
			}
		})
	}
}

func TestListApprovals_OnlyDecidedRequests_SaysHowToSeeThem(t *testing.T) {
	store := approvalStore{dir: t.TempDir()}
	saveRecord(t, store, approvalRecord{Branch: "ticket-1", SHA: "1111111", State: stateApproved, Kinds: []string{kindTests}, Files: []string{"app/x_test.go"}})
	var out strings.Builder

	code := listApprovals(store, false, &out)

	if code != exitPassed || !strings.Contains(out.String(), "no pending approval requests (1 decided; list them with --all)") {
		t.Errorf("exit %d:\n%s", code, out.String())
	}
}

func saveRecord(t *testing.T, store approvalStore, rec approvalRecord) {
	t.Helper()
	if err := store.save(rec); err != nil {
		t.Fatal(err)
	}
}
