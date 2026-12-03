package main

import (
	"context"
	"fmt"
	"strconv"

	"github.com/chromedp/chromedp"
)

// waitForQuestion waits until one question in the list shows exactly text
// with that many upvotes. On timeout it reports the questions the list showed.
func (p *page) waitForQuestion(text string, upvotes int) {
	const listed = `Array.from(document.querySelectorAll('[data-testid="question"]')).map(q => [q.querySelector('[data-testid="question-text"]'), q.querySelector('[data-testid="question-upvotes"]')].map(e => e ? e.textContent.trim() : ""))`
	wait := fmt.Sprintf(`%s.some(([text, upvotes]) => text === %q && upvotes === %q)`, listed, text, strconv.Itoa(upvotes))
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](wait)); err == nil {
		return
	}
	got := runOnPage(p, "reading the questions", chromedp.Evaluate[[][]string](listed))
	p.ui.tester.Fatalf("waiting for the question %q with %d upvotes: after %s the list shows %q", text, upvotes, uiStepTimeout, got)
}
