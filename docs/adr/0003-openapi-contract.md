# 0003. The API contract is OpenAPI, checked in every test

- Status: proposed
- Date: 2026-11-27

## Context
In the first product run the API contract was a prose ADR. It grew to about 200 lines, was edited by 8 of the 14 tickets, and nothing compared it with the server or the UI. The UI (`app/web/app.js`, 510 lines) was untested, and it kept its own copy of the feed order. The ADR itself noted that two browser-side rules "need a manual check".

The contract has to be readable by a person who approves it and by agents on both sides, and a test must fail when either side leaves it.

## Decision
The contract is one OpenAPI 3.1 file, `api/openapi.yaml`. A test-only middleware in `app/contract_test.go`, built on `github.com/getkin/kin-openapi`, checks every request and response that the Go tests, the scenarios and the browser tests send. `api/` is a protected path of the gate, so a change merges only after a human approves it. Rules: `docs/contract.md`.

## Consequences
- The UI and the server cannot drift apart without a red test, as long as tests use the checked helpers. Approved scenarios that call `newServer()` directly stay unchecked.
- Accepting the contract is a gate approval, not a status line that anyone can edit.
- kin-openapi and its dependencies are test-only; the binary does not grow.
- The check does not verify tokens or event stream bodies. Those need their own Go tests.
- Every contract change, even an additive one, waits for a human. That is deliberate, but it costs a round trip per change, so the first version should cover the whole PoC and MVP.

## Rejected alternatives
- **A prose ADR** (the first run): nothing checks it, and it drifts.
- **Go types shared by the server and the tests as the contract:** no schema the UI side can read, and a change to a type silently changes the contract.
- **Generating server code from OpenAPI** (for example oapi-codegen): another tool, generated code to review, and a framework shape for a handful of handlers.
- **Consumer-driven contracts** (Pact): needs a broker or files per consumer, and a JavaScript toolchain for the UI side. With one consumer shipped in the same binary, one checked file is enough.
