package main

import (
	"fmt"
	"strconv"

	"github.com/chromedp/chromedp"
)

// questionIDScript is the id of the shown question with a text, or "".
const questionIDScript = `Array.from(document.querySelectorAll('[data-testid="question"]')).find(item => item.querySelector('[data-testid="question-text"]').textContent === %q)?.dataset.questionId ?? ""`

func (p *page) questionID(text string) string {
	p.waitUntil(fmt.Sprintf("the question %q is shown", text), fmt.Sprintf("("+questionIDScript+`) !== ""`, text))
	return p.read(fmt.Sprintf(questionIDScript, text))
}

// onQuestion selects the element with a test id inside one question.
func (p *page) onQuestion(text, testID string) string {
	return fmt.Sprintf(`[data-question-id="%s"] [data-testid="%s"]`, p.questionID(text), testID)
}

func (p *page) clickVote(text string) {
	runOnPage(p, "voting on "+text, chromedp.Click(chromedp.CSS(p.onQuestion(text, "vote-button")), chromedp.NodeVisible))
}

func (p *page) voteButton(text, property string) string {
	return p.read(fmt.Sprintf(`String(document.querySelector(%q).%s)`, p.onQuestion(text, "vote-button"), property))
}

func (p *page) votePressed(text string) bool {
	return p.voteButton(text, `getAttribute("aria-pressed")`) == "true"
}

func (p *page) voteCount(text string) (int, error) {
	shown := p.read(fmt.Sprintf(`document.querySelector(%q).textContent`, p.onQuestion(text, "vote-count")))
	return strconv.Atoi(shown)
}

// waitForVoteSettled waits until the page has dealt with a tap on the vote
// button: it is usable again, or only Reload room can make it so.
func (p *page) waitForVoteSettled(text string) {
	p.waitUntil("the vote on "+text+" is settled", fmt.Sprintf(
		`!document.querySelector(%q).disabled || !document.querySelector('[data-testid="reload-room-button"]').hidden`,
		p.onQuestion(text, "vote-button")))
}

// upvoteAsThisBrowser sends an upvote from the page with its own browser id,
// which a request from the test cannot do, and returns the status.
func (p *page) upvoteAsThisBrowser(path string) int {
	script := fmt.Sprintf(`fetch(%q, { method: "PUT", headers: { "X-Browser-Id": localStorage.getItem("browserId") ?? "" } }).then(r => r.status)`, path)
	return runOnPage(p, "upvoting through "+path, chromedp.Evaluate[int](script, chromedp.EvalAwaitPromise))
}
