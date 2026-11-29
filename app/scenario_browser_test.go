package main

import (
	"context"
	"errors"

	"github.com/cucumber/godog"
)

// scenarioBrowser is one scenario's app and headless browser. Each named
// visitor ("the host", "attendee A") is a separate device. The browser starts
// on first use and stops after the scenario, which then also fails on script
// errors in the pages and on requests or responses that broke the contract.
type scenarioBrowser struct {
	ui       *uiServer
	visitors map[string]*page
}

var scenarioBrowsers = perScenario[scenarioBrowser]{}

func browserFor(sc *godog.ScenarioContext) *scenarioBrowser {
	return scenarioBrowsers.of(sc, func() *scenarioBrowser {
		browser := &scenarioBrowser{visitors: map[string]*page{}}
		sc.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
			if browser.ui == nil {
				return ctx, err
			}
			return ctx, errors.Join(err, browser.ui.close())
		})
		return browser
	})
}

// visitor returns the tab of the named visitor, on a new device the first time.
func (b *scenarioBrowser) visitor(ctx context.Context, name string) *page {
	if b.ui == nil {
		b.ui = startUIFor(godog.T(ctx))
	}
	if visitor, ok := b.visitors[name]; ok {
		return visitor
	}
	visitor := b.ui.visitor()
	b.visitors[name] = visitor
	return visitor
}
