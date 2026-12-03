package main

import (
	"fmt"

	"github.com/chromedp/chromedp"
)

const (
	screenHeightPixels  = 800
	pageAndWindowWidths = `[document.documentElement.scrollWidth, window.innerWidth]`
)

// setScreenWidth makes the visitor's tab as wide as a screen of width pixels,
// for this tab only and across navigations. Call it before opening the page.
func (p *page) setScreenWidth(width int) {
	runOnPage(p, fmt.Sprintf("setting the screen %d pixels wide", width), chromedp.EmulateViewport(int64(width), screenHeightPixels))
	if got := runOnPage(p, "reading the window width", chromedp.Evaluate[int]("window.innerWidth")); got != width {
		p.ui.tester.Fatalf("setting the screen %d pixels wide: the window is %d pixels wide", width, got)
	}
}

// pageAndWindowWidths returns the scroll width of the page and the width of
// its window. The page scrolls sideways when the first is the larger.
func (p *page) pageAndWindowWidths() (scrollWidth, windowWidth int) {
	widths := runOnPage(p, "reading the page width", chromedp.Evaluate[[]int](pageAndWindowWidths))
	return widths[0], widths[1]
}
