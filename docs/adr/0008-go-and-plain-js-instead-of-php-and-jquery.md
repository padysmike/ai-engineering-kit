# 0008. Go and plain JavaScript instead of PHP and jQuery

- Status: proposed
- Date: 2026-12-03

## Context
The client's notes name jQuery and PHP as the technology. This repository is a Go server that embeds a plain HTML, CSS and JavaScript UI (`docs/ui.md`, ADR 0004). Its merge gate checks Go: formatting, vet, lint, tests with the race detector, scenarios with godog, coverage, and browser tests in headless Chromium. The product must be built today, through that gate.

## Decision
We build Santa Q&A in Go with plain JavaScript modules, without PHP and without jQuery. The client agreed to this on 2026-12-03 when the plan was accepted.

## Consequences
- Every check of the gate applies to the product from the first ticket: contract checks, scenarios and browser tests run without new tooling.
- One binary serves the API and the UI. That fits the in-memory rooms of ADR 0007: one long-running process holds the state. PHP's request-per-process model would need an external store for it.
- Modern browsers offer what jQuery was used for: `querySelector`, `fetch` and `classList`. The page loads nothing from another site, so it also works offline and when the gate checks it.
- Hosting needs a place to run a binary or a container, not shared PHP hosting. If the client must host on PHP-only hosting, this ADR has to be revisited before release.
- People who know only PHP and jQuery will need to read Go and plain JavaScript to maintain it.

## Rejected alternatives
- **PHP and jQuery, as asked:** the gate, the contract check and the browser test helpers would have to be rebuilt for PHP before the first feature. In-memory room state does not survive between PHP requests without an extra store.
- **Go server with jQuery in the UI:** a vendored third-party file for little gain. `docs/ui.md` forbids loading it from a CDN, and a framework or library needs its own ADR.
