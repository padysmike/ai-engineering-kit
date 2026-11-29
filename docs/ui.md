# The web UI

The UI is plain HTML, CSS and JavaScript modules in `app/web/`, embedded in the server binary with `go:embed`. There is no framework, no package manager and no build step. It is tested in headless Chromium from ordinary Go tests, so `make check` and the gate run the UI tests like any other, and the gate protects approved UI tests like any other `*_test.go`. Why: `docs/adr/0004-ui-tested-in-headless-chromium.md`. The `build-ui` skill plans the screens and builds each ticket's part.

## Files
| File | Role |
|---|---|
| `index.html` | the page and its static structure; loads `app.js` as a module |
| `app.js` | start, routing between screens, the device's stored identity |
| `api.js` | the only module that calls `fetch`; one exported function per `operationId` of `api/openapi.yaml`, with the same name |
| `screens/<name>.js` | one module per screen once `app.js` grows past about 200 lines |
| `style.css` | all styles |

## Rules
- **The server owns the rules.** The UI shows what the server returns: order, limits, permissions. Do not sort, filter or validate in the browser what the server already decides. If instant feedback needs a copy of a rule, such as a character counter, the server stays the authority and a UI test covers the copy.
- **Only the contract.** The UI calls only operations in `api/openapi.yaml`, only through `api.js`. A call outside the contract fails the tests.
- **Test ids.** Every element a test reads or clicks has a `data-testid` in kebab-case, named in the UI ADR. Repeated items share one id, for example every post's text is `post-text`. Tests never select by class, tag or visible text.
- **Every state is visible.** Each screen shows loading, empty and error states. A refusal from the server shows its `message` in the one `role="alert"` element, `data-testid="error"`. A button is disabled while its request runs, so a double click cannot send twice.
- **Server text is text.** Insert it with `textContent` or `createElement`, never with `innerHTML`, so a post cannot inject markup.
- **No script errors.** An uncaught exception or a `console.error` in the page fails the browser test.
- **Accessible and small.** Inputs have labels, actions are `<button>`, forms submit with Enter, and the page works 360 pixels wide.
- **Nothing from other sites.** No CDN, no web fonts, no analytics: the gate runs offline, and so does the page.
- **Identity per device.** A token the server issued is kept in `sessionStorage` (one tab) or `localStorage` (the device), as the UI ADR says, and is sent only in the `Authorization` header.

## Tests
Browser tests live in `app/<feature>_ui_test.go`, named `TestUI_<Screen>_<Condition>_<Result>` or table-driven as in `docs/testing.md`. The helpers are in `app/ui_test.go`:

| Helper | Does |
|---|---|
| `ui := startUI(t)` | starts the app behind the contract check and a headless browser; stops both at the end of the test |
| `ui.visitor()` | a new tab on a new device: its own storage. Call it twice for a host and an attendee |
| `page.open(path)` | navigates, for example `page.open("/#/rooms/ABC123")` |
| `page.click(id)`, `page.fill(id, text)` | act on the element with that `data-testid` once it is visible |
| `page.text(id)`, `page.texts(id)` | the text of one element, or of every element with the id |
| `page.waitForText(id, want)` | waits until a request or a live update has shown `want` |
| `page.isVisible(id)` | whether the element is shown |
| `page.evaluate(script)` | a script in the page, only for setup that has no control in the UI |

A scenario that a person does in the browser uses the same pages through `browserFor(sc).visitor(ctx, "the host")` in its step file; see `docs/scenarios.md`.

Every helper waits up to five seconds and fails the test with what it waited for. Three things fail a test without an assertion: a request or response outside the contract, an uncaught exception, and a `console.error`.

A browser test takes about 0.3 seconds. Test what the browser adds: that actions reach the server, that results and refusals show, that two visitors see each other's changes. Test the rules themselves in Go, where they are fast.

## Running
- `make ui` runs only the browser tests; `make check` runs them with everything else.
- They need Chromium (or Chrome) on the `PATH`, or its path in `BROWSER_PATH`. Without it they are skipped with a message. With `REQUIRE_BROWSER=1`, which the gate sets, a missing browser fails them.
- The gate's check image includes Chromium. After `gate/checks.Dockerfile` changes, rebuild the image (`gate/README.md`).

## Limits
- JavaScript coverage is not measured. The coverage checks count Go only, so a review must check that each UI change has a browser test.
- Only Chromium is tested. Other browsers need a manual check before a release.
