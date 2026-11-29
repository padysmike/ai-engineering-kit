package main

import (
	"context"
	"fmt"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/kb"
)

// waitUntil waits for a script to give true.
func (p *page) waitUntil(what, script string) {
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](script)); err != nil {
		p.ui.tester.Fatalf("waiting until %s: %v", what, err)
	}
}

// paste replaces the value of a field at once, as pasting does.
func (p *page) paste(testID, text string) {
	runOnPage(p, "waiting for "+testID, chromedp.Query(byTestID(testID), chromedp.NodeVisible))
	script := fmt.Sprintf(`(() => { const e = document.querySelector(%q); e.value = %q; e.dispatchEvent(new Event("input", { bubbles: true })); return true })()`, string(byTestID(testID)), text)
	runOnPage(p, "pasting into "+testID, chromedp.Evaluate[bool](script))
}

// keepTyping types into a field after what it already holds.
func (p *page) keepTyping(testID, keys string) {
	runOnPage(p, "typing into "+testID, chromedp.SendKeys(byTestID(testID), keys))
}

func (p *page) pressShiftEnter() {
	runOnPage(p, "pressing Shift+Enter", chromedp.KeyEvent(kb.Enter, chromedp.KeyModifiers(chromedp.ModifierShift)))
}

func (p *page) value(testID string) string {
	return p.read(fmt.Sprintf(`document.querySelector(%q).value`, string(byTestID(testID))))
}

// fetchRoomText is the room exactly as this device receives it.
func (p *page) fetchRoomText(code string) string {
	script := fmt.Sprintf(`fetch("/api/rooms/%s", { headers: { "X-Browser-Id": localStorage.getItem("browserId") } }).then(r => r.text())`, code)
	return runOnPage(p, "loading the room "+code, chromedp.Evaluate[string](script, chromedp.EvalAwaitPromise))
}
