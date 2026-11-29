package main

import (
	"strings"
	"testing"
	"time"
)

func pendingAt(t *testing.T, sha string) approvalStore {
	t.Helper()
	store := approvalStore{dir: t.TempDir()}
	saveRecord(t, store, approvalRecord{Branch: "ticket-7", SHA: sha, PR: 7, Kinds: []string{kindTests}, Files: []string{"scenarios/a.feature"}, State: statePending, RequestedAt: time.Now()})
	return store
}

func TestDecideApproval_PinnedRef(t *testing.T) {
	tests := []struct {
		name      string
		ref       string
		wantCode  int
		wantState string
	}{
		{"WHEN the branch is pinned to the pending commit THEN it is approved", "ticket-7@abc1234", exitPassed, stateApproved},
		{"WHEN the pull request is pinned to a commit prefix THEN it is approved", "7@abc1", exitPassed, stateApproved},
		{"WHEN the pin names another commit THEN nothing is decided", "ticket-7@fff0000", exitError, statePending},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			store := pendingAt(t, "abc1234def")
			var out strings.Builder

			code := decideApproval(store, tc.ref, stateApproved, "", &out)

			got, _ := store.lookup("ticket-7", "abc1234def")
			if code != tc.wantCode || got.State != tc.wantState {
				t.Errorf("exit %d, state %q\n%s", code, got.State, out.String())
			}
		})
	}
}

func TestDecideApproval_PinnedToOldCommit_SaysTheBranchChanged(t *testing.T) {
	store := pendingAt(t, "def4567aaa")
	var out strings.Builder

	decideApproval(store, "ticket-7@abc1234", stateApproved, "", &out)

	if !strings.Contains(out.String(), "pending at def4567a, not abc1234") {
		t.Errorf("output: %q", out.String())
	}
}

func TestDecideApproval_Decided_RecordsWhenAndWho(t *testing.T) {
	store := pendingAt(t, "abc1234")
	var out strings.Builder

	decideApproval(store, "ticket-7", stateApproved, "", &out)

	got, _ := store.lookup("ticket-7", "abc1234")
	if got.DecidedAt.IsZero() || got.DecidedBy == "" {
		t.Errorf("record %+v", got)
	}
}

func TestDecision_ConfirmDeclined_NothingDecided(t *testing.T) {
	store := pendingAt(t, "abc1234")
	asked := false
	d := decision{ref: "ticket-7", state: stateApproved, confirm: func(approvalRecord, string) bool { asked = true; return false }}
	var out strings.Builder

	code := d.apply(store, &out)

	got, _ := store.lookup("ticket-7", "abc1234")
	if !asked || code != exitError || got.State != statePending {
		t.Errorf("asked %v, exit %d, state %q", asked, code, got.State)
	}
}

func TestDecision_PinnedRef_DoesNotAsk(t *testing.T) {
	store := pendingAt(t, "abc1234")
	d := decision{ref: "ticket-7@abc1234", state: stateApproved, confirm: func(approvalRecord, string) bool { t.Error("asked"); return false }}
	var out strings.Builder

	code := d.apply(store, &out)

	if code != exitPassed {
		t.Errorf("exit %d\n%s", code, out.String())
	}
}

func TestApprovals_NewCommitWhilePending_OldRequestSuperseded(t *testing.T) {
	dir := newRepo(t)
	branchWith(t, dir, "ticket-9", func() { write(t, dir, "scenarios/health.feature", "Feature: reworded\n") })
	store := &approvalStore{dir: t.TempDir()}
	opts := options{
		repo: dir, base: "main", branch: "ticket-9", targets: splitList(testTargets),
		protected: splitList(defaultProtected), approvals: store, notify: &strings.Builder{},
	}
	var first, second strings.Builder
	execute(opts, &first)
	oldSHA := strings.TrimSpace(runGit(t, dir, "rev-parse", "ticket-9"))
	runGit(t, dir, "checkout", "-q", "ticket-9")
	write(t, dir, "scenarios/health.feature", "Feature: reworded again\n")
	commitAll(t, dir, "again")
	runGit(t, dir, "checkout", "-q", "main")

	code := execute(opts, &second)

	old, _ := store.lookup("ticket-9", oldSHA)
	if code != exitNeedsApproval || old.State != stateSuperseded {
		t.Errorf("exit %d, old request %q\n%s", code, old.State, second.String())
	}
}

func TestRequestApproval_ApprovedForLessThanNeeded_AsksAgainForAll(t *testing.T) {
	store := &approvalStore{dir: t.TempDir()}
	saveRecord(t, *store, approvalRecord{Branch: "ticket-7", SHA: "abc", Kinds: []string{kindTests}, Files: []string{"app/a_test.go"}, State: stateApproved})
	o := options{branch: "ticket-7", approvals: store}
	results := []result{{name: "protected", approval: &approvalNeed{kind: kindProtected, files: []string{"Makefile"}}}}

	oc := requestApproval(o, outcome{results: results, sha: "abc"})

	got, _ := store.lookup("ticket-7", "abc")
	if !oc.pending || got.State != statePending || !got.covers(kindTests) || !got.covers(kindProtected) {
		t.Errorf("pending %v, record %+v", oc.pending, got)
	}
}

func TestListApprovals_All_PendingFirstThenDoneNewestFirst(t *testing.T) {
	store := approvalStore{dir: t.TempDir()}
	now := time.Now()
	saveRecord(t, store, approvalRecord{Branch: "ticket-1", SHA: "1111111", State: stateApproved, Kinds: []string{kindTests}, RequestedAt: now.Add(-3 * time.Hour), DecidedAt: now.Add(-2 * time.Hour)})
	saveRecord(t, store, approvalRecord{Branch: "ticket-3", SHA: "3333333", State: stateDenied, Reason: "keep it", Kinds: []string{kindTests}, RequestedAt: now.Add(-3 * time.Hour), DecidedAt: now.Add(-time.Hour)})
	saveRecord(t, store, approvalRecord{Branch: "ticket-2", SHA: "2222222", PR: 2, State: statePending, Kinds: []string{kindProtected}, Files: []string{"Makefile"}, RequestedAt: now})
	var out strings.Builder

	listApprovals(store, true, &out)

	got := out.String()
	order := []string{"Waiting for you (1)", "ticket-2", "Makefile", "gate approve 2@2222222", "Done", "ticket-3", "reason: keep it", "ticket-1"}
	last := -1
	for _, w := range order {
		i := strings.Index(got, w)
		if i <= last {
			t.Fatalf("%q missing or out of order:\n%s", w, got)
		}
		last = i
	}
}

func TestListApprovals_PendingAndDecided_DefaultCountsDecided(t *testing.T) {
	store := pendingAt(t, "abc1234")
	saveRecord(t, store, approvalRecord{Branch: "ticket-1", SHA: "1111111", State: stateApproved, Kinds: []string{kindTests}})
	var out strings.Builder

	listApprovals(store, false, &out)

	if !strings.Contains(out.String(), "1 decided: gate approvals --all") || strings.Contains(out.String(), "ticket-1") {
		t.Errorf("output:\n%s", out.String())
	}
}

func TestAgo(t *testing.T) {
	now := time.Now()
	tests := []struct {
		name string
		at   time.Time
		want string
	}{
		{"WHEN there is no time THEN nothing is shown", time.Time{}, ""},
		{"WHEN seconds passed THEN it says just now", now.Add(-10 * time.Second), "just now"},
		{"WHEN minutes passed THEN it shows minutes", now.Add(-5 * time.Minute), "5m ago"},
		{"WHEN hours passed THEN it shows hours", now.Add(-3 * time.Hour), "3h ago"},
		{"WHEN days passed THEN it shows days", now.Add(-50 * time.Hour), "2d ago"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := ago(now, tc.at)

			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}
