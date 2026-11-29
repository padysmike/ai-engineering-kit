package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

const (
	kindTests     = "tests"
	kindProtected = "protected"

	statePending    = "pending"
	stateApproved   = "approved"
	stateDenied     = "denied"
	stateSuperseded = "superseded"

	stateDirEnv     = "GATE_STATE_DIR"
	stateDirName    = ".gate"
	approvalsFolder = "approvals"
)

var unsafeFileChars = regexp.MustCompile(`[^A-Za-z0-9._-]`)

type approvalNeed struct {
	kind  string
	files []string
}

type approvalRecord struct {
	Branch      string    `json:"branch"`
	SHA         string    `json:"sha"`
	PR          int       `json:"pr,omitempty"`
	Kinds       []string  `json:"kinds"`
	Files       []string  `json:"files"`
	State       string    `json:"state"`
	Reason      string    `json:"reason,omitempty"`
	RequestedAt time.Time `json:"requestedAt"`
	DecidedAt   time.Time `json:"decidedAt,omitempty"`
	DecidedBy   string    `json:"decidedBy,omitempty"`
}

type approvalStore struct {
	dir string
}

func defaultStateDir() string {
	if dir := os.Getenv(stateDirEnv); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return stateDirName
	}
	return filepath.Join(home, stateDirName)
}

func (s approvalStore) path(branch, sha string) string {
	name := unsafeFileChars.ReplaceAllString(branch, "_") + "@" + sha + ".json"
	return filepath.Join(s.dir, approvalsFolder, name)
}

func (s approvalStore) lookup(branch, sha string) (approvalRecord, bool) {
	raw, err := os.ReadFile(s.path(branch, sha))
	if err != nil {
		return approvalRecord{}, false
	}
	var rec approvalRecord
	if json.Unmarshal(raw, &rec) != nil {
		return approvalRecord{}, false
	}
	return rec, true
}

func (s approvalStore) save(rec approvalRecord) error {
	path := s.path(rec.Branch, rec.SHA)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	raw, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	// A rename is atomic, so a gate run never reads a half-written decision.
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func (s approvalStore) list() ([]approvalRecord, error) {
	entries, err := os.ReadDir(filepath.Join(s.dir, approvalsFolder))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var records []approvalRecord
	for _, entry := range entries {
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(s.dir, approvalsFolder, entry.Name()))
		if err != nil {
			continue
		}
		var rec approvalRecord
		if json.Unmarshal(raw, &rec) == nil {
			records = append(records, rec)
		}
	}
	sort.Slice(records, func(i, j int) bool { return records[i].RequestedAt.Before(records[j].RequestedAt) })
	return records, nil
}

// pendingFor finds the pending request that ref names. A ref is a branch or a
// pull request number, optionally pinned to a commit: "ticket-7@abc1234" or
// "7@abc1234". A pinned ref refuses to decide a request at another commit, so a
// push between your review and your decision cannot slip in unseen.
func (s approvalStore) pendingFor(ref string) (approvalRecord, error) {
	records, err := s.list()
	if err != nil {
		return approvalRecord{}, err
	}
	name, commit, _ := strings.Cut(ref, "@")
	var match *approvalRecord
	for i := range records {
		if records[i].State == statePending && refersTo(records[i], name) {
			match = &records[i]
		}
	}
	if match == nil {
		return approvalRecord{}, fmt.Errorf("no pending approval for %q", name)
	}
	if commit != "" && !strings.HasPrefix(match.SHA, commit) {
		return approvalRecord{}, fmt.Errorf("%s is now pending at %s, not %s: the branch changed, review it again", name, short(match.SHA), commit)
	}
	return *match, nil
}

func refersTo(rec approvalRecord, ref string) bool {
	if n, err := strconv.Atoi(ref); err == nil {
		return rec.PR == n
	}
	return rec.Branch == ref
}

// supersede closes the older pending requests of a branch, so that only the
// request for its latest commit waits for a decision.
func (s approvalStore) supersede(branch, sha string) error {
	records, err := s.list()
	if err != nil {
		return err
	}
	for _, rec := range records {
		if rec.Branch != branch || rec.SHA == sha || rec.State != statePending {
			continue
		}
		rec.State, rec.DecidedAt = stateSuperseded, time.Now().UTC()
		if err := s.save(rec); err != nil {
			return err
		}
	}
	return nil
}

func newApprovalRecord(o options, sha string, needs []approvalNeed) approvalRecord {
	rec := approvalRecord{Branch: o.name(), SHA: sha, PR: o.prNumber, State: statePending, RequestedAt: time.Now().UTC()}
	for _, n := range needs {
		rec.Kinds = append(rec.Kinds, n.kind)
		rec.Files = append(rec.Files, n.files...)
	}
	rec.Kinds, rec.Files = unique(rec.Kinds), unique(rec.Files)
	return rec
}

func (r approvalRecord) coversAll(needs []approvalNeed) bool {
	for _, n := range needs {
		if !r.covers(n.kind) {
			return false
		}
	}
	return true
}

func (r approvalRecord) covers(kind string) bool {
	for _, k := range r.Kinds {
		if k == kind {
			return true
		}
	}
	return false
}

func applyApproval(o options, sha string) options {
	if o.approvals == nil {
		return o
	}
	rec, found := o.approvals.lookup(o.name(), sha)
	if !found || rec.State != stateApproved {
		return o
	}
	o.allowTestChanges = o.allowTestChanges || rec.covers(kindTests)
	o.allowProtected = o.allowProtected || rec.covers(kindProtected)
	return o
}

func approvalNeeds(results []result) ([]approvalNeed, bool) {
	var needs []approvalNeed
	for _, r := range results {
		if r.ok {
			continue
		}
		if r.approval == nil {
			return nil, false
		}
		needs = append(needs, *r.approval)
	}
	return needs, len(needs) > 0
}

func requestApproval(o options, oc outcome) outcome {
	if o.approvals == nil {
		return oc
	}
	needs, ok := approvalNeeds(oc.results)
	if !ok {
		return oc
	}
	rec, found := o.approvals.lookup(o.name(), oc.sha)
	switch {
	case found && rec.State == stateDenied:
		oc.results = annotateFailure(oc.results, "approval denied: "+rec.Reason)
	case found && rec.State == statePending:
		oc.pending = true
	case found && rec.State == stateApproved && rec.coversAll(needs):
		return oc
	case found && rec.State == stateApproved:
		// The commit now needs more than was approved, for example because the
		// base protects more paths. Ask again for everything, old and new.
		oc = createRequest(o, oc, append(needs, rec.asNeeds()...))
	default:
		oc = createRequest(o, oc, needs)
	}
	return oc
}

func (r approvalRecord) asNeeds() []approvalNeed {
	needs := make([]approvalNeed, 0, len(r.Kinds))
	for _, k := range r.Kinds {
		needs = append(needs, approvalNeed{kind: k, files: r.Files})
	}
	return needs
}

func createRequest(o options, oc outcome, needs []approvalNeed) outcome {
	rec := newApprovalRecord(o, oc.sha, needs)
	err := o.approvals.save(rec)
	if err == nil {
		err = o.approvals.supersede(rec.Branch, rec.SHA)
	}
	if err != nil {
		oc.results = annotateFailure(oc.results, "could not record the approval request: "+err.Error())
		return oc
	}
	oc.pending = true
	if o.notify != nil {
		say(o.notify, "approval requested: %s\n  approve with: gate approve %s\n", rec.describe(), rec.pinnedRef())
	}
	return oc
}

func annotateFailure(results []result, line string) []result {
	for i := range results {
		if !results[i].ok {
			results[i].detail = append(results[i].detail, line)
			return results
		}
	}
	return results
}

func runApprovals(cmd string, args []string, out io.Writer) int {
	return runApprovalsAsking(cmd, args, out, nil)
}

// runApprovalsAsking runs an approval command. When confirm is set, approve and
// deny without a pinned commit show the request and ask before deciding.
func runApprovalsAsking(cmd string, args []string, out io.Writer, confirm confirmer) int {
	fs := flag.NewFlagSet("gate "+cmd, flag.ContinueOnError)
	fs.SetOutput(out)
	state := fs.String("state", defaultStateDir(), "directory that holds approval requests")
	reason := fs.String("reason", "", "reason shown to the agent when denying")
	all := fs.Bool("all", false, "approvals: also list requests that were already decided")
	refs, err := parseInAnyOrder(fs, args)
	if err != nil {
		return exitError
	}
	if err := checkApprovalArguments(cmd, refs, *reason); err != nil {
		say(out, "gate: %v\n", err)
		return exitError
	}
	store := approvalStore{dir: *state}
	d := decision{ref: strings.Join(refs, ""), state: stateApproved, confirm: confirm}
	switch cmd {
	case "approvals":
		return listApprovals(store, *all, out)
	case "deny":
		d.state, d.reason = stateDenied, *reason
	}
	return d.apply(store, out)
}

// parseInAnyOrder also reads the flags written after an argument. The flag
// package stops at the first argument and would silently drop them.
func parseInAnyOrder(flags *flag.FlagSet, args []string) ([]string, error) {
	var positional []string
	for {
		if err := flags.Parse(args); err != nil {
			return nil, err
		}
		if flags.NArg() == 0 {
			return positional, nil
		}
		positional = append(positional, flags.Arg(0))
		args = flags.Args()[1:]
	}
}

func checkApprovalArguments(cmd string, refs []string, reason string) error {
	if cmd == "approvals" && len(refs) > 0 {
		return fmt.Errorf("approvals takes no branch or pull request, got %q", refs)
	}
	if len(refs) > 1 {
		return fmt.Errorf("name one branch or pull request number, got %q; put a reason with spaces in quotes", refs)
	}
	if cmd != "deny" && reason != "" {
		return fmt.Errorf("--reason only applies to deny")
	}
	return nil
}

// confirmer asks the human whether to decide rec as state.
type confirmer func(rec approvalRecord, state string) bool

type decision struct {
	ref, state, reason string
	confirm            confirmer
}

func decideApproval(store approvalStore, ref, state, reason string, out io.Writer) int {
	return decision{ref: ref, state: state, reason: reason}.apply(store, out)
}

func (d decision) apply(store approvalStore, out io.Writer) int {
	if d.ref == "" {
		say(out, "gate: a branch name or pull request number is required\n")
		return exitError
	}
	rec, err := store.pendingFor(d.ref)
	if err != nil {
		say(out, "gate: %v\n", err)
		return exitError
	}
	if d.confirm != nil && !strings.Contains(d.ref, "@") && !d.confirm(rec, d.state) {
		say(out, "nothing decided\n")
		return exitError
	}
	rec.State, rec.Reason = d.state, d.reason
	rec.DecidedAt, rec.DecidedBy = time.Now().UTC(), currentUser()
	if err := store.save(rec); err != nil {
		say(out, "gate: %v\n", err)
		return exitError
	}
	say(out, "%s\n", rec.describe())
	return exitPassed
}

func currentUser() string {
	if u, err := user.Current(); err == nil {
		return u.Username
	}
	if name := os.Getenv("USER"); name != "" {
		return name
	}
	return fmt.Sprintf("uid %d", os.Getuid())
}
