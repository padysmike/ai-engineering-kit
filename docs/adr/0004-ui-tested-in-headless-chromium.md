# 0004. Plain JavaScript modules, tested in headless Chromium from Go

- Status: proposed
- Date: 2026-11-27

## Context
The product needs a small web UI that agents can build ticket by ticket and that the gate can test. The gate runs `make check` in a container without network or secrets, with Go only. Any UI test that does not run there is a soft rule. The gate protects approved tests by their name, `*_test.go`.

## Decision
- The UI is plain HTML, CSS and JavaScript modules in `app/web/`, embedded in the binary. No framework, package manager or build step. Rules: `docs/ui.md`.
- UI tests are Go tests that drive headless Chromium through `github.com/chromedp/chromedp`, with helpers in `app/ui_test.go`. Scenario steps can drive the same browser. The app is served through the contract check (ADR 0003).
- The check image installs Chromium. The gate sets `REQUIRE_BROWSER=1`, so a missing browser fails the check there. Locally the tests are skipped with a message.
- Chromium runs with its sandbox off, because the gate's container drops every capability. It loads only the app under test.

## Consequences
- UI tests run in `make check` and in the gate, count as approved tests once merged, and need no second toolchain.
- An uncaught exception or a `console.error` in the page fails the test.
- The check image grows by Chromium (several hundred megabytes) and must be rebuilt.
- A browser test takes about 0.3 seconds, so rules are still tested in Go.
- JavaScript coverage is not measured, and only Chromium is tested.
- chromedp changed its API in late 2026 (generic actions). Feature tests use the helpers only, so a later change touches one file.

## Rejected alternatives
- **Playwright with Node:** the better tool for a front-end team, but it brings npm, a second test language, browser downloads that need network, and tests the gate does not recognise as approved.
- **Server-rendered HTML tested with `httptest` only:** fast and simple, but it cannot test the JavaScript that live updates need, and it changes how the server is built.
- **A front-end framework with a bundler:** a build step and a dependency tree for a few screens.
- **Manual checks of the UI** (the first run): nothing stops a regression.
