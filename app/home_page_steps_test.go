package main

import (
	"context"

	"github.com/cucumber/godog"
)

func init() {
	registerSteps(func(sc *godog.ScenarioContext) {
		browser := browserFor(sc)

		sc.Step(`^a visitor opens the home page$`, func(ctx context.Context) {
			browser.visitor(ctx, "visitor").open("/")
		})
		sc.Step(`^the page shows the service status "([^"]*)"$`, func(ctx context.Context, want string) {
			browser.visitor(ctx, "visitor").waitForText("service-status", want)
		})
	})
}
