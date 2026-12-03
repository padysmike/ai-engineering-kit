package main

import (
	"context"
	"fmt"

	"github.com/chromedp/chromedp"
)

const (
	santaState   = `(() => { const s = document.querySelector('[data-testid="santa"]'); return s ? (!s.closest("[hidden]") && s.getClientRects().length > 0 ? "shown, " : "hidden, ") + s.dataset.action : "no santa" })()`
	soundsPlayed = `Number(document.body.dataset.soundsPlayed ?? 0)`
)

// waitForSanta waits until Santa is shown doing action. Santa acts for only
// two seconds, so it polls from the start. On timeout it reports his state.
func (p *page) waitForSanta(action string) {
	wait := fmt.Sprintf(`%s === %q`, santaState, "shown, "+action)
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](wait)); err == nil {
		return
	}
	got := runOnPage(p, "reading Santa", chromedp.Evaluate[string](santaState))
	p.ui.tester.Fatalf("waiting for Santa %s: after %s he is %s", action, uiStepTimeout, got)
}

// waitForSoundsPlayed waits until the page has counted want sounds. On
// timeout it reports the count.
func (p *page) waitForSoundsPlayed(want int) {
	wait := fmt.Sprintf(`%s === %d`, soundsPlayed, want)
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](wait)); err == nil {
		return
	}
	got := readOnPage[int](p, soundsPlayed)
	p.ui.tester.Fatalf("waiting for %d sounds played: after %s the page counted %d", want, uiStepTimeout, got)
}

// waitForAttribute waits until the element's attribute has the value want.
// On timeout it reports the value it had.
func (p *page) waitForAttribute(testID, attribute, want string) {
	read := fmt.Sprintf(`document.querySelector(%q)?.getAttribute(%q) ?? "no such element or attribute"`, string(byTestID(testID)), attribute)
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](fmt.Sprintf(`(%s) === %q`, read, want))); err == nil {
		return
	}
	got := runOnPage(p, "reading "+attribute+" of "+testID, chromedp.Evaluate[string](read))
	p.ui.tester.Fatalf("waiting for %s %s=%q: after %s it is %q", testID, attribute, want, uiStepTimeout, got)
}
