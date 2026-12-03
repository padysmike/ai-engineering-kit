package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/chromedp/chromedp"
)

// waitForQuestionTexts waits until the list shows exactly these question
// texts, in this order. On timeout it reports the texts the list showed.
func (p *page) waitForQuestionTexts(want []string) {
	const listed = `Array.from(document.querySelectorAll('[data-testid="question-text"]')).map(e => e.textContent.trim())`
	encoded, err := json.Marshal(want)
	if err != nil {
		p.ui.tester.Fatalf("encoding the questions %q: %v", want, err)
	}
	wait := fmt.Sprintf(`((got, want) => got.length === want.length && got.every((text, i) => text === want[i]))(%s, %s)`, listed, encoded)
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](wait)); err == nil {
		return
	}
	got := runOnPage(p, "reading the questions", chromedp.Evaluate[[]string](listed))
	p.ui.tester.Fatalf("waiting for the questions %q: after %s the list shows %q", want, uiStepTimeout, got)
}
