package main

import (
	"testing"

	"github.com/cucumber/godog"
)

var stepRegistrars []func(*godog.ScenarioContext)

func registerSteps(r func(*godog.ScenarioContext)) { stepRegistrars = append(stepRegistrars, r) }

func initializeScenario(sc *godog.ScenarioContext) {
	for _, r := range stepRegistrars {
		r(sc)
	}
}

func TestFeatures(t *testing.T) {
	suite := godog.TestSuite{
		ScenarioInitializer: initializeScenario,
		Options: &godog.Options{
			Format:   "pretty",
			Paths:    []string{"../scenarios"},
			Strict:   true,
			TestingT: t,
		},
	}

	if suite.Run() != 0 {
		t.Fatal("scenarios failed")
	}
}

// The map is unguarded: godog must run the scenarios one at a time.
type perScenario[T any] map[*godog.ScenarioContext]*T

func (p perScenario[T]) of(sc *godog.ScenarioContext, create func() *T) *T {
	state, ok := p[sc]
	if !ok {
		state = create()
		p[sc] = state
	}
	return state
}
