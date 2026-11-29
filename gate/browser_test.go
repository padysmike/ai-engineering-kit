package main

import (
	"strings"
	"testing"
)

func TestDockerArgs_Run_BrowserTestsRequired(t *testing.T) {
	run := checkRun{dir: "/tmp/gate-1/wt", target: "test", baseSHA: "abc", diffFile: "/tmp/gate-1/changes.diff", modCache: "/home/u/go/pkg/mod"}

	args := strings.Join(sandbox{image: "checks:1"}.dockerArgs(run), " ")

	if !strings.Contains(args, "-e REQUIRE_BROWSER=1") {
		t.Errorf("docker args lack REQUIRE_BROWSER=1: %s", args)
	}
}

func TestCleanEnv_LocalRun_BrowserTestsRequired(t *testing.T) {
	cmd := sandbox{}.command(t.Context(), checkRun{dir: t.TempDir(), target: "test"})

	if !strings.Contains(strings.Join(cmd.Env, "\n"), "REQUIRE_BROWSER=1") {
		t.Errorf("local check env lacks REQUIRE_BROWSER=1")
	}
}

func TestDefaultProtected_Contract_NeedsApproval(t *testing.T) {
	if !matchesAny("api/openapi.yaml", splitList(defaultProtected)) {
		t.Errorf("api/openapi.yaml is not protected by default: %s", defaultProtected)
	}
}
