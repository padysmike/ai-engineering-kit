package main

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/chromedp/chromedp"
)

// reactionTestIDs maps each emoji of the set to the test id of its button.
var reactionTestIDs = map[string]string{
	"👍": "reaction-thumbs-up", "❤️": "reaction-heart", "😂": "reaction-joy", "🤔": "reaction-thinking", "👏": "reaction-clap",
}

func (p *page) reactionButton(text, emoji, property string) string {
	return p.read(fmt.Sprintf(`String(document.querySelector(%q).%s)`, p.onQuestion(text, reactionTestIDs[emoji]), property))
}

func (p *page) tapReaction(text, emoji string) {
	selector := p.onQuestion(text, reactionTestIDs[emoji])
	runOnPage(p, "tapping "+emoji+" on "+text, chromedp.Click(chromedp.CSS(selector), chromedp.NodeVisible))
}

func (p *page) reactionPressed(text, emoji string) bool {
	return p.reactionButton(text, emoji, `getAttribute("aria-pressed")`) == "true"
}

func (p *page) reactionCount(text, emoji string) (int, error) {
	selector := p.onQuestion(text, reactionTestIDs[emoji]+"-count")
	return strconv.Atoi(p.read(fmt.Sprintf(`document.querySelector(%q).textContent`, selector)))
}

// waitForReactionSettled waits until the page has dealt with a tap: the button
// is usable again, or only Reload room can make it so.
func (p *page) waitForReactionSettled(text, emoji string) {
	p.waitUntil("the "+emoji+" on "+text+" is settled", fmt.Sprintf(
		`!document.querySelector(%q).disabled || !document.querySelector('[data-testid="reload-room-button"]').hidden`,
		p.onQuestion(text, reactionTestIDs[emoji])))
}

// requestAsThisBrowser sends a request from the page with the page's own
// browser id, which a request from the test cannot do, and gives the answer.
func (p *page) requestAsThisBrowser(method, path string) (attempt, error) {
	script := fmt.Sprintf(`fetch(%q, { method: %q, headers: { "X-Browser-Id": localStorage.getItem("browserId") ?? "" } }).then(async r => JSON.stringify({ status: r.status, message: (await r.json()).message ?? "" }))`, path, method)
	answer := runOnPage(p, method+" "+path, chromedp.Evaluate[string](script, chromedp.EvalAwaitPromise))
	var decoded struct {
		Status  int    `json:"status"`
		Message string `json:"message"`
	}
	err := json.Unmarshal([]byte(answer), &decoded)
	return attempt{status: decoded.Status, message: decoded.Message}, err
}
