package main

import (
	"errors"
	"fmt"
	"time"

	"github.com/chromedp/chromedp"
)

// liveDeadline is how soon after an action everyone in a room has to see it.
const liveDeadline = time.Second

const (
	// markPage leaves a mark that a reload would wipe.
	markPage = `(() => { window.notReloaded = true; return true })()`
	// recordActions notes when the page last sent a request that changes a room.
	// All pages run on one machine, so their clocks can be compared.
	recordActions = `(() => { window.actionSentAt = 0; const real = window.fetch; window.fetch = (path, options) => { if ((options?.method ?? "GET") !== "GET") window.actionSentAt = Date.now(); return real(path, options) }; return true })()`
	// recordRoom keeps what the room showed, and when, from now on. A question
	// is noted with the text of every element in it that has a test id.
	recordRoom = `(() => {
		window.roomLog = [];
		const parts = item => Object.fromEntries(Array.from(item.querySelectorAll("[data-testid]"), e => [e.dataset.testid, e.closest("[hidden]") ? null : e.textContent]));
		const note = () => window.roomLog.push({
			at: Date.now(),
			closed: !document.querySelector('[data-testid="closed-notice"]').hidden,
			questions: Array.from(document.querySelectorAll('[data-testid="question"]'), parts),
		});
		new MutationObserver(note).observe(document.getElementById("room-content"), { subtree: true, childList: true, characterData: true, attributes: true });
		note();
		return true })()`
	// firstShown is when the log first matches, or 0 while it does not.
	firstShown = `(window.roomLog.find(room => (%s)(room))?.at ?? 0)`
)

// watchForChanges prepares a page that is in a room, both to act in it and to
// watch it: later checks tell when something appeared, and that the page was
// not loaded again.
func (p *page) watchForChanges() {
	for _, script := range []string{markPage, recordActions, recordRoom} {
		p.evaluate(script)
	}
}

func (p *page) stillNotReloaded() error {
	if p.read(`String(window.notReloaded === true)`) != "true" {
		return errors.New("the page was loaded again")
	}
	return nil
}

func (p *page) number(script string) int64 {
	return runOnPage(p, "reading "+script, chromedp.Evaluate[int64](script))
}

// shownVotes lists the shown questions with their vote counts, in order.
const shownVotes = `JSON.stringify(Array.from(document.querySelectorAll('[data-testid="question"]'), q => [q.querySelector('[data-testid="question-text"]').textContent, q.querySelector('[data-testid="vote-count"]').textContent]))`

// waitToShowAs waits until the page lists what the other one does, so that a
// later match cannot come from a state the page had not caught up from.
func (p *page) waitToShowAs(other *page) {
	p.waitUntil("the pages show the same questions and votes", fmt.Sprintf(shownVotes+` === %q`, other.read(shownVotes)))
}

// showedInTime waits until the watcher's room matches, then checks that this
// took at most liveDeadline from the actor's last action and that the watcher
// did not reload. matches is a script function of a room as recordRoom notes it.
func showedInTime(actor, watcher *page, matches string) error {
	script := fmt.Sprintf(firstShown, matches)
	watcher.waitUntil("the room shows the change", script+` > 0`)
	sentAt := actor.number(`window.actionSentAt`)
	if sentAt == 0 {
		return errors.New("the actor's page recorded no action")
	}
	took := time.Duration(watcher.number(script)-sentAt) * time.Millisecond
	if took < 0 || took > liveDeadline {
		return fmt.Errorf("the change appeared %s after the action, want within %s", took, liveDeadline)
	}
	return watcher.stillNotReloaded()
}

// questionShows is a matches function: a question with the text, and with that
// many votes unless votes is negative, listed above another one unless empty.
func questionShows(text string, votes int, above string) string {
	return fmt.Sprintf(`room => {
		const at = wanted => room.questions.findIndex(q => q["question-text"] === wanted);
		const found = at(%q);
		return found >= 0 && (%d < 0 || room.questions[found]["vote-count"] === String(%d)) && (%q === "" || at(%q) > found) }`,
		text, votes, votes, above, above)
}
