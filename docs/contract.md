# The API contract

`api/openapi.yaml` (OpenAPI 3.1) is the contract between the web UI and the server. The `define-contract` skill writes it; a human accepts it at the gate, because `api/` is a protected path. Why OpenAPI and how it is checked: `docs/adr/0003-openapi-contract.md`.

## How it is enforced
`app/contract_test.go` wraps the server in a check that compares every request and every response with the contract:

| Where | How |
|---|---|
| Go tests | `contractCheckedServer(t)` instead of `newServer()` |
| Browser tests | `startUI(t)` serves the app through the check, so every `fetch` of the page is checked |
| Scenarios driving the browser | `browserFor(sc)`, the same check |

The check fails the test when:
- a request does not match its operation: an unknown query value, a body that breaks the schema, a missing required field;
- a response has a status that the operation does not list, or a body that breaks the schema;
- the server answers with JSON on a path and method that the contract does not have.

It does not check tokens (the server's own tests do) or the messages on a WebSocket: of that operation it checks only the upgrade (test the messages in Go against their schemas). Static files, the HTML, CSS and JavaScript of the UI, are not part of the contract.

Approved scenarios that call `newServer()` directly are not checked; write new tests with the helpers above.

## Rules
- **One operation per action or view.** Every operation has an `operationId` in lowerCamelCase that starts with a verb: `createItem`, `listItems`, `archiveItem`. `app/web/api.js` exports a function with exactly that name. `TestContract_EveryOperationHasAnID` fails without one.
- **Paths.** Put the product's operations under `/api/`, for example `/api/items/{id}`, so that they never collide with the UI's files. `/healthz` stays where it is.
- **Every status is listed**, including each refusal: `400` for invalid input, `401` without a valid token, `403` for a token that may not do this, `404` for something unknown, `409` when the state does not allow it. An unlisted status fails the tests.
- **One error format** for every refusal, chosen in the contract ADR. The default is `application/json` with `{"message": "Item not found"}`, a sentence the UI can show as it is.
- **Schemas** live under `components/schemas` and use the product's words. Response objects set `additionalProperties: false` and list `required` fields, so a field that the server adds without the contract fails the tests. Add an `example` to each schema; it helps whoever builds the UI.
- **Identity.** Tokens travel in `Authorization: Bearer <token>`, declared as a `bearerAuth` security scheme and set per operation. Never put a token in a URL.
- **Live updates** arrive over a WebSocket, as `docs/adr/0006-live-qa-api.md` decides. The upgrade is one `GET` operation that lists status `101` and each refusal of the upgrade. Describe in the operation's `description` which messages each side sends and when, with their schemas under `components/schemas`. Actions stay HTTP operations, never WebSocket messages.
- **No versions.** The UI is embedded in the same binary as the server, so they always ship together. A breaking change is allowed, in its own pull request, approved by a human (see the `define-contract` skill).
- **Only what the scenarios need.** No operation, field or status "for later".
