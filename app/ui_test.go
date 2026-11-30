package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http/httptest"
	"os"
	"os/exec"
	"runtime/pprof"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"
)

const (
	uiStepTimeout = 5 * time.Second
	// Starting the browser, opening a tab and the teardown cannot be given a
	// context with a deadline, so within limits them. They normally take about
	// a second or less.
	browserStepLimit = 30 * time.Second
	teardownLimit    = 30 * time.Second
	// A browser that has not closed by itself in this time is killed.
	browserCloseLimit   = 10 * time.Second
	requireBrowserEnv   = "REQUIRE_BROWSER"
	browserPathEnv      = "BROWSER_PATH"
	testIDSelectorShape = `[data-testid=%q]`
)

var browserNames = []string{"chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "headless-shell"}

// uiTester is what the browser helpers need from a test. *testing.T and
// godog.T(ctx) both provide it.
type uiTester interface {
	Fatalf(format string, args ...any)
	Log(args ...any)
	SkipNow()
}

// uiServer is the app behind a contract check, opened by one headless browser.
// Each visitor gets its own browser context: separate storage, like a second device.
type uiServer struct {
	tester   uiTester
	url      string
	browser  context.Context
	contract *contractCheck
	mu       sync.Mutex
	stops    []func()
	// stopping names what the teardown is stopping at the moment.
	stopping atomic.Value
	errors   []string
}

// startUI starts the app and a headless browser for one Go test and stops
// both when the test ends. Scenario steps use startUIFor and close instead.
func startUI(t *testing.T) *uiServer {
	t.Helper()
	ui := startUIFor(t)
	t.Cleanup(func() {
		if err := ui.close(); err != nil {
			t.Error(err)
		}
	})
	return ui
}

func startUIFor(tester uiTester) *uiServer {
	browserPath := findBrowser()
	if browserPath == "" {
		if os.Getenv(requireBrowserEnv) == "1" {
			tester.Fatalf("no headless browser found (%s); install chromium or set %s", strings.Join(browserNames, ", "), browserPathEnv)
		}
		tester.Log("skipping: no headless browser found; install chromium or set " + browserPathEnv)
		tester.SkipNow()
	}
	contract, err := newContractCheck()
	if err != nil {
		tester.Fatalf("%v", err)
	}
	server := httptest.NewServer(contract.wrap(newServer()))
	options := append(slices.Clone(chromedp.DefaultExecAllocatorOptions[:]),
		chromedp.ExecPath(browserPath),
		chromedp.NoSandbox,
		chromedp.Flag("disable-dev-shm-usage", true),
	)
	allocator, cancelAllocator := chromedp.NewExecAllocator(context.Background(), options...)
	browser, cancelBrowser := chromedp.NewContext(allocator)
	ui := &uiServer{tester: tester, url: server.URL, browser: browser, contract: contract}
	ui.stops = []func(){
		ui.namedStop("the app's server", server.Close),
		ui.namedStop("the browser process", cancelAllocator),
		ui.namedStop("the browser", cancelBrowser),
	}
	// The browser lives as long as the context of this first Do.
	if err := within(tester, browserStepLimit, func() error { return chromedp.Do(browser) }); err != nil {
		tester.Fatalf("starting the browser %s: %v", browserPath, errors.Join(err, ui.stop()))
	}
	// Only a browser that has started can be asked to close. Asking one that
	// never did would leave its cancel waiting for ever.
	ui.stops = append(ui.stops, ui.namedStop("the browser, asked to close", func() { closeBrowser(tester, browser) }))
	return ui
}

// closeBrowser lets the browser close by itself, so that it ends more of its own
// processes than when it is killed. Each one it leaves behind falls to the
// container's first process. The gate counts the approved tests with go as that
// process, which does not reap them, and they fill the container's process limit
// until a new tab no longer answers.
func closeBrowser(tester uiTester, browser context.Context) {
	limited, cancel := context.WithTimeout(browser, browserCloseLimit)
	defer cancel()
	// If it fails, the next step of the teardown kills the browser.
	if err := chromedp.Cancel(limited); err != nil {
		tester.Log("the browser did not close by itself: " + err.Error())
	}
}

// within runs a step and gives up on it after limit. A step that is given up on
// keeps running, as it may not heed its context, and every goroutine is logged
// to show where it is stuck.
func within(tester uiTester, limit time.Duration, step func() error) error {
	done := make(chan error, 1)
	go func() { done <- step() }()
	select {
	case err := <-done:
		return err
	case <-time.After(limit):
		tester.Log("the goroutines when the time ran out:\n" + allGoroutines())
		return fmt.Errorf("did not finish within %s", limit)
	}
}

func allGoroutines() string {
	var dump bytes.Buffer
	if err := pprof.Lookup("goroutine").WriteTo(&dump, 2); err != nil {
		return err.Error()
	}
	return dump.String()
}

func findBrowser() string {
	if path := os.Getenv(browserPathEnv); path != "" {
		return path
	}
	for _, name := range browserNames {
		if path, err := exec.LookPath(name); err == nil {
			return path
		}
	}
	return ""
}

// namedStop is a step of the teardown that says what it is stopping.
func (ui *uiServer) namedStop(name string, stop func()) func() {
	return func() {
		ui.stopping.Store(name)
		stop()
	}
}

// stop runs the teardown, last started first.
func (ui *uiServer) stop() error {
	ui.mu.Lock()
	stops := ui.stops
	ui.stops = nil
	ui.mu.Unlock()
	err := within(ui.tester, teardownLimit, func() error {
		for i := len(stops) - 1; i >= 0; i-- {
			// A step without a name of its own was added by a test.
			ui.stopping.Store("what a test added to the teardown")
			stops[i]()
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("the teardown %w: it was stopping %v", err, ui.stopping.Load())
	}
	return nil
}

// close stops the browser and the server, and reports a teardown that did not
// finish, script errors in the pages and requests or responses that broke the
// contract.
func (ui *uiServer) close() error {
	stopErr := ui.stop()
	ui.mu.Lock()
	defer ui.mu.Unlock()
	var pageErrors error
	if len(ui.errors) > 0 {
		pageErrors = errors.New("errors in the page:\n  " + strings.Join(ui.errors, "\n  "))
	}
	return errors.Join(stopErr, pageErrors, ui.contract.err())
}

func (ui *uiServer) recordPageError(message string) {
	ui.mu.Lock()
	defer ui.mu.Unlock()
	ui.errors = append(ui.errors, message)
}

// visitor opens a new, isolated browser context: a new device with empty storage.
// The tab lives as long as the context of its first Run, so that context has no
// deadline.
func (ui *uiServer) visitor() *page {
	ctx, cancel := chromedp.NewContext(ui.browser, chromedp.WithNewBrowserContext(), chromedp.WithListener(ui.watchPage))
	ui.mu.Lock()
	ui.stops = append(ui.stops, ui.namedStop("a tab", cancel))
	ui.mu.Unlock()
	if err := within(ui.tester, browserStepLimit, func() error { return chromedp.Do(ctx) }); err != nil {
		ui.tester.Fatalf("opening a tab: %v", err)
	}
	return &page{ui: ui, ctx: ctx}
}

func (ui *uiServer) watchPage(event any) {
	switch event := event.(type) {
	case *runtime.EventExceptionThrown:
		ui.recordPageError(exceptionText(event.ExceptionDetails))
	case *runtime.EventConsoleAPICalled:
		if event.Type == runtime.ConsoleAPICalledTypeError {
			ui.recordPageError("console.error: " + consoleText(event.Args))
		}
	}
}

func exceptionText(details *runtime.ExceptionDetails) string {
	text := details.Text
	if details.Exception != nil && details.Exception.Description != "" {
		text = details.Exception.Description
	}
	return fmt.Sprintf("%s (%s:%d)", text, details.URL, details.LineNumber+1)
}

func consoleText(args []*runtime.RemoteObject) string {
	parts := make([]string, 0, len(args))
	for _, arg := range args {
		if arg.Description != "" {
			parts = append(parts, arg.Description)
			continue
		}
		parts = append(parts, string(arg.Value))
	}
	return strings.Join(parts, " ")
}

// page is one visitor's tab. Elements are found by their data-testid.
type page struct {
	ui  *uiServer
	ctx context.Context
}

func byTestID(testID string) chromedp.CSS {
	return chromedp.CSS(fmt.Sprintf(testIDSelectorShape, testID))
}

func runOnPage[T any](p *page, what string, action chromedp.Action[T]) T {
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	value, err := chromedp.Run(ctx, action)
	if err != nil {
		p.ui.tester.Fatalf("%s: %v", what, err)
	}
	return value
}

func (p *page) open(path string) {
	runOnPage(p, "opening "+path, chromedp.Navigate(p.ui.url+path))
}

func (p *page) click(testID string) {
	runOnPage(p, "clicking "+testID, chromedp.Click(byTestID(testID), chromedp.NodeVisible))
}

// fill replaces the value of an input or textarea with text, typed key by key.
func (p *page) fill(testID, text string) {
	selector := byTestID(testID)
	clear := fmt.Sprintf(`(() => { const e = document.querySelector(%q); e.value = ""; e.dispatchEvent(new Event("input", { bubbles: true })); return true })()`, string(selector))
	runOnPage(p, "waiting for "+testID, chromedp.Query(selector, chromedp.NodeVisible))
	runOnPage(p, "clearing "+testID, chromedp.Evaluate[bool](clear))
	runOnPage(p, "typing into "+testID, chromedp.SendKeys(selector, text))
}

// text waits until the element is visible and returns its trimmed text.
func (p *page) text(testID string) string {
	return strings.TrimSpace(runOnPage(p, "reading "+testID, chromedp.Text(byTestID(testID), chromedp.NodeVisible)))
}

// texts returns the trimmed texts of every element with the test id, in page order.
func (p *page) texts(testID string) []string {
	script := fmt.Sprintf(`Array.from(document.querySelectorAll(%q)).map(e => e.textContent.trim())`, string(byTestID(testID)))
	return runOnPage(p, "reading every "+testID, chromedp.Evaluate[[]string](script))
}

// waitForText waits until the element shows exactly want, for content that
// arrives after a request or a live update. On timeout it reports what the
// element showed instead.
func (p *page) waitForText(testID, want string) {
	selector := string(byTestID(testID))
	wait := fmt.Sprintf(`(() => { const e = document.querySelector(%q); return !!e && e.textContent.trim() === %q })()`, selector, want)
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](wait)); err == nil {
		return
	}
	shown := fmt.Sprintf(`(() => { const e = document.querySelector(%q); return e ? JSON.stringify(e.textContent.trim()) : "no such element" })()`, selector)
	got := runOnPage(p, "reading "+testID, chromedp.Evaluate[string](shown))
	p.ui.tester.Fatalf("waiting for %s to show %q: after %s it shows %s", testID, want, uiStepTimeout, got)
}

// isVisible reports whether an element with the test id is rendered and not hidden.
func (p *page) isVisible(testID string) bool {
	script := fmt.Sprintf(`(() => { const e = document.querySelector(%q); return !!e && !e.closest("[hidden]") && e.getClientRects().length > 0 })()`, string(byTestID(testID)))
	return runOnPage(p, "checking whether "+testID+" is visible", chromedp.Evaluate[bool](script))
}

// evaluate runs a script in the page and waits for its promise, for setups
// that have no control in the UI.
func (p *page) evaluate(script string) {
	runOnPage(p, "running "+script, chromedp.Evaluate[any](script, chromedp.EvalAwaitPromise))
}

func TestUI_HomePage_ShowsServiceStatus(t *testing.T) {
	ui := startUI(t)
	visitor := ui.visitor()

	visitor.open("/")

	visitor.waitForText("service-status", "ok")
	if visitor.isVisible("error") {
		t.Errorf("error shown: %q", visitor.text("error"))
	}
}

func TestUI_ScriptError_FailsTheTest(t *testing.T) {
	ui := startUI(t)
	visitor := ui.visitor()
	visitor.open("/")

	visitor.evaluate(`new Promise(resolve => { setTimeout(() => { throw new Error("boom") }); setTimeout(resolve, 50) })`)

	err := ui.close()
	if err == nil || !strings.Contains(err.Error(), "boom") {
		t.Errorf("close() = %v, want the page error", err)
	}
	ui.errors = nil
}

func TestUI_RequestOutsideTheContract_FailsTheTest(t *testing.T) {
	ui := startUI(t)
	visitor := ui.visitor()
	visitor.open("/")

	visitor.evaluate(`fetch("/healthz", { method: "POST" }).then(r => r.status)`)

	err := ui.contract.err()
	if err == nil || !strings.Contains(err.Error(), "POST /healthz") {
		t.Errorf("contract err = %v, want the POST reported", err)
	}
	ui.contract.violations = nil
}

func TestUI_PageHelpers_ActOnElementsByTestID(t *testing.T) {
	ui := startUI(t)
	visitor := ui.visitor()
	visitor.open("/")
	visitor.evaluate(`(() => {
		const input = Object.assign(document.createElement("input"), { value: "old" });
		input.dataset.testid = "fixture-input";
		const button = Object.assign(document.createElement("button"), { textContent: "Add" });
		button.dataset.testid = "fixture-add";
		const list = document.createElement("ul");
		button.onclick = () => {
			const item = Object.assign(document.createElement("li"), { textContent: input.value });
			item.dataset.testid = "fixture-item";
			list.append(item);
		};
		document.body.append(input, button, list);
	})()`)

	visitor.fill("fixture-input", "first")
	visitor.click("fixture-add")
	visitor.fill("fixture-input", "second")
	visitor.click("fixture-add")

	if got, want := visitor.texts("fixture-item"), []string{"first", "second"}; !slices.Equal(got, want) {
		t.Errorf("items = %q, want %q", got, want)
	}
}
