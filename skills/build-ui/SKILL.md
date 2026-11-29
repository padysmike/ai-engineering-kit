---
name: build-ui
description: Plan the screens of the web UI from docs/product.md, or build one ticket's part of the UI in app/web (plain HTML, CSS and JavaScript modules, no build step) against the API contract, with headless browser tests. Use before the first implementation ticket to plan the screens, and in every ticket whose feature a person sees or does in the browser, for example a Linear issue.
license: MIT
metadata:
  invocation: manual
---

# Build the UI

Read `docs/ui.md` first. It holds the rules and the test helpers.

## Plan the screens
Once, after the spec and the contract (`define-contract`), before the first implementation ticket.

1. Read `docs/product.md`, every feature file on the spec branch, `api/openapi.yaml` and `docs/ui.md`.
2. List the screens. For each one write who sees it, what it shows, and which actions it offers, each with the `operationId` it calls.
3. For each screen write its states: loading, empty, and each refusal the contract lists, with the message the person sees.
4. Write the flows between the screens: the URL of each screen (for example `#/rooms/ABC123`), and what a device remembers between visits and where.
5. Name the `data-testid` of every element a test will read or click. These names are the vocabulary of the UI tests and the browser steps, so keep them stable.
6. Map each feature file to the screens it touches.
7. Record it with `record-decision` as the UI ADR. Do not build anything yet. A human accepts the ADR before the first ticket starts.

## Build a ticket
Input: the ticket (for example a Linear issue) with its feature file, the UI ADR and `api/openapi.yaml`. Work inside `implement-ticket`, on the ticket's branch, together with the server code: one ticket delivers its feature in the server and in the UI.

1. Read `docs/ui.md`, the UI ADR, the contract and the existing files in `app/web/`.
2. If an operation the ticket needs is missing from the contract, stop and use `define-contract` first. Do not call an endpoint that the contract does not list: the tests fail on it.
3. For each operation the ticket uses, add a function to `app/web/api.js`, named exactly as its `operationId`, unless it exists.
4. Build the ticket's part of the screens, following the rules in `docs/ui.md`. Show what the server returns; do not repeat a business rule in the browser.
5. Write browser tests in a new `app/<feature>_ui_test.go`: each action succeeds, each refusal shows its message, the empty state, and, when two people take part, one test with two visitors.
6. If the feature file describes what a person does or sees in the browser, write its steps with `write-steps` so that they drive the browser through `browserFor(sc)`.
7. Run `make ui` while you work and `make check` at the end. Without Chromium the UI tests are skipped with a message, and the gate fails them. Install Chromium, or say in your report that you could not run them.

## Never
- Never call a change done because the page renders. A test that clicks through it must pass.
- Never add a framework, a package manager, a bundler or a file loaded from another site. If the product outgrows plain modules, ask a human for an ADR.
- Never edit an approved test to make the UI pass.
