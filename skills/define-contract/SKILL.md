---
name: define-contract
description: Write or change the API contract between the web UI and the server as OpenAPI in api/openapi.yaml, which every test checks. Use after the spec and before the first implementation ticket, and whenever a ticket needs an operation or a field that the contract lacks.
license: MIT
metadata:
  invocation: manual
---

# Define the contract

The contract is `api/openapi.yaml`. Every request and response in the Go tests, the scenarios and the browser tests is checked against it, so the UI and the server cannot drift apart unnoticed. `api/` is a protected path: the gate merges a change to it only after a human approves it. That approval is the acceptance of the contract.

## Inputs
- **First version:** `docs/product.md`, every feature file on the spec branch (for example `git show origin/ticket-0-spec:scenarios/<file>`) and the accepted ADRs.
- **A change during implementation:** the tracker issue (for example in Linear) with its feature file. Change only what that issue needs.

## Write
1. Read `docs/contract.md`, the current `api/openapi.yaml` and, if it exists, the UI ADR.
2. List every action a person takes and every view they read in the feature files. Each becomes one operation. An operation that no feature file needs does not go in.
3. For each operation, write the `operationId`, path, method, request body, security, and every response status with its schema, including every refusal the scenarios describe. Follow `docs/contract.md`.
4. Use the product's words for names, the same as in the scenarios.
5. Run `make check`. It validates the file. Operations that are not implemented yet are fine: the check looks only at the requests and responses that tests send.
6. Write one short ADR with `record-decision` for what the file cannot show: how a caller is identified, how live updates arrive, the error format, and the rejected alternatives. Do not copy the endpoint list into the ADR; the file is the only copy.
7. At the end of your answer, list for each feature file the operations it uses, and list the open questions. Where you picked a provisional answer, say so in the operation's `description`.
8. Commit on its own branch (for example `ticket-<id>-api-contract`), with nothing else in it, and use `open-pr`. The gate answers `NEEDS APPROVAL`; a human reads the contract and approves or denies it.

## Change an accepted contract
- Change the contract in its own pull request, before the feature that needs it, so that the human approves the contract alone.
- Say in the pull request whether the change is additive (a new operation, a new optional field, a new status) or breaking (a renamed or removed field or operation, a new required field). For a breaking change, list the UI code and tests that must change with it. The UI ships inside the same binary as the server, so there are no old clients and no versions to keep.
- Never loosen a schema to make a failing test pass. A test that breaks the contract shows a bug in the server, the UI or the contract; find out which, and ask a human if it is the contract.

## Tracker
If a tracker is connected, add to each issue the operations it implements, by `operationId`. If the roadmap already exists, update the issues; otherwise `plan-roadmap` copies them in.
