package main

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/chromedp/chromedp"
	"github.com/cucumber/godog"
)

// waitForTextInAny waits until one of the elements shows exactly want, for a
// message that a screen shows in one of several places. On timeout it reports
// what each element showed instead.
func (p *page) waitForTextInAny(testIDs []string, want string) {
	selectors := make([]string, len(testIDs))
	for i, id := range testIDs {
		selectors[i] = string(byTestID(id))
	}
	encoded, err := json.Marshal(selectors)
	if err != nil {
		p.ui.tester.Fatalf("encoding selectors %v: %v", selectors, err)
	}
	list := string(encoded)
	wait := fmt.Sprintf(`%s.some(s => { const e = document.querySelector(s); return !!e && e.textContent.trim() === %q })`, list, want)
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](wait)); err == nil {
		return
	}
	shown := fmt.Sprintf(`%s.map(s => { const e = document.querySelector(s); return s + ": " + (e ? JSON.stringify(e.textContent.trim()) : "no such element") }).join(", ")`, list)
	got := runOnPage(p, "reading "+strings.Join(testIDs, ", "), chromedp.Evaluate[string](shown))
	p.ui.tester.Fatalf("waiting for %s to show %q: after %s they show %s", strings.Join(testIDs, " or "), want, uiStepTimeout, got)
}

// serverURL is the address of the scenario's app, for setup steps that call
// the API directly. Those requests pass the same contract check as the pages.
func (b *scenarioBrowser) serverURL(ctx context.Context) string {
	if b.ui == nil {
		b.ui = startUIFor(godog.T(ctx))
	}
	return b.ui.url
}
