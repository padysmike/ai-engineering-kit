package main

import (
	"context"
	"fmt"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/input"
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

// pressEnter presses Enter in a field as a keyboard does: the key down carries
// the text, so a page that cancels it also stops the line break. The helpers
// that type with SendKeys send the text separately, and Chrome inserts it even
// after the page cancelled the key.
func (p *page) pressEnter(testID string, modifiers ...chromedp.Modifier) {
	runOnPage(p, "focusing "+testID, chromedp.Focus(byTestID(testID)))
	events := kb.Encode('\r')
	down, up := *events[0], *events[len(events)-1]
	down.Text, down.UnmodifiedText = "\r", "\r"
	runOnPage(p, "pressing Enter in "+testID, chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		for _, event := range []input.DispatchKeyEventParams{down, up} {
			chromedp.KeyModifiers(modifiers...)(&event)
			if _, err := cdp.Call(ctx, t, input.DispatchKeyEvent, event); err != nil {
				return err
			}
		}
		return nil
	}))
}

// keepTyping types into a field after what it already holds.
func (p *page) keepTyping(testID, text string) {
	runOnPage(p, "typing into "+testID, chromedp.SendKeys(byTestID(testID), text))
}

func (p *page) value(testID string) string {
	return p.read(fmt.Sprintf(`document.querySelector(%q).value`, string(byTestID(testID))))
}

// fetchRoomText is the room exactly as this device receives it.
func (p *page) fetchRoomText(code string) string {
	script := fmt.Sprintf(`fetch("/api/rooms/%s", { headers: { "X-Browser-Id": localStorage.getItem("browserId") } }).then(r => r.text())`, code)
	return runOnPage(p, "loading the room "+code, chromedp.Evaluate[string](script, chromedp.EvalAwaitPromise))
}
