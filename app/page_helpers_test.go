package main

import (
	"fmt"

	"github.com/chromedp/chromedp"
)

// location is the full address the tab shows.
func (p *page) location() string {
	return runOnPage(p, "reading the address", chromedp.Location())
}

func (p *page) reload() {
	runOnPage(p, "reloading", chromedp.Reload())
}

// read returns the value of a script that gives a string.
func (p *page) read(script string) string {
	return runOnPage(p, "reading "+script, chromedp.Evaluate[string](script))
}

// stored is the value kept in the device's localStorage, or "" without one.
func (p *page) stored(key string) string {
	return p.read(fmt.Sprintf(`localStorage.getItem(%q) ?? ""`, key))
}

func (p *page) focusedTestID() string {
	return p.read(`document.activeElement?.dataset.testid ?? ""`)
}

// visibleFields names every form field the page shows, by its test id or, if
// it has none, by its tag and type.
func (p *page) visibleFields() []string {
	script := `Array.from(document.querySelectorAll("input, textarea, select, [contenteditable]"))
		.filter(e => !e.closest("[hidden]") && e.getClientRects().length > 0)
		.map(e => e.dataset.testid || e.tagName.toLowerCase() + ":" + e.type)`
	return runOnPage(p, "listing the form fields", chromedp.Evaluate[[]string](script))
}
