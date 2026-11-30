package main

import (
	"fmt"

	"github.com/chromedp/chromedp"
)

// clickOnQuestion clicks the element with a test id inside one question.
func (p *page) clickOnQuestion(text, testID string) {
	selector := p.onQuestion(text, testID)
	runOnPage(p, "clicking "+testID+" of "+text, chromedp.Click(chromedp.CSS(selector), chromedp.NodeVisible))
}

// questionState reads a property of an element inside one question.
func (p *page) questionState(text, testID, property string) string {
	return p.read(fmt.Sprintf(`String(document.querySelector(%q)?.%s)`, p.onQuestion(text, testID), property))
}

// waitForFocusOnQuestion waits until a question itself has the focus.
func (p *page) waitForFocusOnQuestion(text string) {
	p.waitUntil("the focus is on the question "+text,
		fmt.Sprintf(`document.activeElement?.dataset.questionId === %q`, p.questionID(text)))
}

// waitForFocusInQuestion waits until an element inside a question has the focus.
func (p *page) waitForFocusInQuestion(text, testID string) {
	p.waitUntil("the focus is on "+testID+" of "+text,
		fmt.Sprintf(`document.activeElement === document.querySelector(%q)`, p.onQuestion(text, testID)))
}
