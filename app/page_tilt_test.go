package main

import (
	"context"
	"fmt"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/emulation"
	"github.com/chromedp/chromedp"
)

// listMotion reads the question list's tilt flag and its computed animation:
// "none" means the list stands still. A list without the flag has not been
// drawn from getRoom yet.
const listMotion = `(() => { const e = document.querySelector('[data-testid="question-list"]'); return e ? { tilting: e.dataset.tilting ?? "", animation: getComputedStyle(e).animationName } : { tilting: "", animation: "no such element" } })()`

type questionListMotion struct {
	Tilting   string `json:"tilting"`
	Animation string `json:"animation"`
}

// emulateReducedMotion makes the tab report prefers-reduced-motion: reduce,
// like a device whose owner asked for less motion. Call it before the tab
// opens a page; it holds for every later navigation of the tab.
func (p *page) emulateReducedMotion() {
	reduce := emulation.SetEmulatedMediaParams{Features: []*emulation.MediaFeature{{Name: "prefers-reduced-motion", Value: "reduce"}}}
	runOnPage(p, "emulating reduced motion", chromedp.Func(func(ctx context.Context, t *chromedp.Target) error {
		_, err := cdp.Call(ctx, t, emulation.SetEmulatedMedia, reduce)
		return err
	}))
}

// waitForTilt waits until the question list moves: its computed animation is
// not "none".
func (p *page) waitForTilt() {
	p.waitForListMotion(`m.animation !== "none" && m.animation !== "no such element"`, "tilt")
}

// waitForStillList waits until the list has been drawn from getRoom and then
// stands still: it has a tilt flag, true or false, and no animation.
func (p *page) waitForStillList() {
	p.waitForListMotion(`m.tilting !== "" && m.animation === "none"`, "stand still after the room was drawn")
}

func (p *page) waitForListMotion(condition, want string) {
	wait := fmt.Sprintf(`(m => %s)(%s)`, condition, listMotion)
	ctx, cancel := context.WithTimeout(p.ctx, uiStepTimeout)
	defer cancel()
	if _, err := chromedp.Run(ctx, chromedp.Poll[bool](wait)); err == nil {
		return
	}
	got := p.listMotion()
	p.ui.tester.Fatalf("waiting for the question list to %s: after %s it has data-tilting %q and animation-name %q", want, uiStepTimeout, got.Tilting, got.Animation)
}

func (p *page) listMotion() questionListMotion {
	return readOnPage[questionListMotion](p, listMotion)
}
