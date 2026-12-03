package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/chromedp/chromedp"
)

const listedQuestions = `Array.from(document.querySelectorAll('[data-testid="question"]')).map(q => [q.querySelector('[data-testid="question-text"]'), q.querySelector('[data-testid="question-upvotes"]')].map(e => e ? e.textContent.trim() : ""))`

// upvote clicks the upvote button of the question that shows exactly text,
// once the question is listed and its button is enabled. The button is found
// by the question's text again at the moment of the click.
func (p *page) upvote(text string) {
	buttonOf := fmt.Sprintf(`Array.from(document.querySelectorAll('[data-testid="question"]')).find(q => q.querySelector('[data-testid="question-text"]')?.textContent.trim() === %q)?.querySelector('[data-testid="upvote"]')`, text)
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](fmt.Sprintf(`(b => !!b && !b.disabled)(%s)`, buttonOf))); err != nil {
		got := runOnPage(p, "reading the questions", chromedp.Evaluate[[][]string](listedQuestions))
		p.ui.tester.Fatalf("waiting to upvote %q: after %s the list shows %q, none with an enabled upvote button", text, uiStepTimeout, got)
	}
	runOnPage(p, "clicking upvote on "+text, chromedp.Click(chromedp.JSPath(buttonOf), chromedp.NodeVisible))
}

// waitForQuestionList waits until the list shows exactly these questions, as
// [text, upvotes] pairs in this order. On timeout it reports what it showed.
func (p *page) waitForQuestionList(want [][]string) {
	encoded, err := json.Marshal(want)
	if err != nil {
		p.ui.tester.Fatalf("encoding the questions %q: %v", want, err)
	}
	wait := fmt.Sprintf(`JSON.stringify(%s) === %q`, listedQuestions, encoded)
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](wait)); err == nil {
		return
	}
	got := runOnPage(p, "reading the questions", chromedp.Evaluate[[][]string](listedQuestions))
	p.ui.tester.Fatalf("waiting for the questions %q in this order: after %s the list shows %q", want, uiStepTimeout, got)
}
