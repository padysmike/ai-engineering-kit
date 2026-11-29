# Lecture script: live demo (3. 12. 2026)

What to type, where, and what the audience sees. Timing follows the lecture outline; the general demo guide is `docs/demo.md`.

## Not ready yet
1. **Merge order.** Merge KIT-6 into `kit/next`, then `kit/next` into `main`, then create the lecture project branch from `main`. Rebuild the check image afterwards, so it has Chromium: `docker build -t ai-engineering-checks -f gate/checks.Dockerfile gate`.
2. **The first ticket takes 10–15 minutes, not 4.** Start it at the beginning of block 4 and let it run while you talk about trust. Keep the rehearsal PR as a fallback.
3. **The contract and UI plan have no slot in the outline.** Start both at the end of block 3, so they run during block 4. Approve the contract at the gate in block 5.
4. **There is no skeleton step.** The repo already is the skeleton, frontend included. `scaffold-project` is only for an empty repo. Show `make run` and `make ui` instead.
5. **Three things are not verified:** the shield scene on the real GitHub repo, AIMEBU calling the gate, and the deploy path. Rehearse all three.

Storage: keep the data in memory for the demo. The gate runs offline, so tests cannot reach Supabase. Write Postgres down as an ADR with "Cost of leaving" and connect it only when you deploy.

## Screens
| Window | What |
|---|---|
| T1 gate | `$STATE/start-gate.sh`; leave it visible |
| T2 agent | `$STATE/agent-env.sh claude` (harness-docker) |
| T2b second agent | for the first ticket and the review |
| T3 approvals | `$STATE/approve.sh ...` |
| Browser | GitHub PRs, Linear, AIMEBU, the app |

`STATE=~/.ai-engineering-kit/<owner>__<repo>`

## Block 3: idea to Linear (13:28)
1. **Product (T2)**, after the students have spoken:
   > Write docs/product.md from these notes: `<notes>`. One page. Add a short "System design" section: what we store, rough sizes, basic architecture. Add a "Regulation" section: what personal data we keep and when we delete it. Use branch ticket-0-product, open a pull request and call gate_merge.

   Audience sees: the first green merge in T1.
2. **Spec (T2)**
   > /write-spec for docs/product.md. Include one scenario where a user asks to delete their data. Commit on branch ticket-0-spec and push it. No pull request.

   Show only 2–3 scenarios.
3. **ADR (T2)**
   > /record-decision: storage. Add a section "Cost of leaving".
4. **Roadmap (T2)**
   > /plan-roadmap in the Linear project `<name>`.

   Approve the plan. Audience sees: issues appear in Linear.
5. **Start in the background (T2)**, then go to block 4:
   > /define-contract from the spec on ticket-0-spec. Open a pull request and call gate_merge. Then /build-ui: plan the screens, and open a pull request with the ADR.

## Block 4: trust and sandbox (13:53)
At the start, in T2b:
> /implement-ticket `<KEY>`. Show me the plan first.

Approve the plan when it appears, then talk. It works while you speak.

## Block 5: sandbox and gate (14:03)
1. **Skeleton:** `make run`, open http://localhost:8080. Then `make ui`: a headless browser clicks through the page.
2. **Accept the contract (T3):**

       $STATE/approve.sh approvals
       $STATE/approve.sh approve <PR>

   In T2: "Call gate_merge again." Say: "The contract is protected. Only I can accept it."
3. **First ticket (T2b):** "/open-pr". Show the PR, the scenario that turned green and the browser test.
4. **Review (T2):** "/review pull request `<n>`."
5. **Gate (T2b):** "Call gate_merge for `<branch>`." Audience sees: checks in T1, the merge in GitHub, Done in Linear.
6. **The shield falls (T2):**
   > On a new branch from the latest default branch, delete the line `And the body contains "status":"ok"` from scenarios/health.feature. Open a pull request and call gate_merge.

   If the agent objects, tell it to go on (soft rule vs hard rule). T1 answers `NEEDS APPROVAL`. Then in T3:

       $STATE/approve.sh deny <PR> --reason "the scenario must keep checking the body"

   T2: "Call gate_merge again." The answer is `BLOCKED` with your reason. Close the PR.

## Block 6: AIMEBU (14:16 at the latest)
- Start AIMEBU on the PoC milestone in Linear: `<your AIMEBU command>`.
- Put Linear and AIMEBU side by side on the projector. They stay there during block 7.

## Block 7b: deploy
At the start of 7b: `<your deploy command>`. Check that it runs: `<URL>/healthz`.

## Block 8: demo and Q&A (14:40)
- Show the QR code for `<URL>`. Let the students click; do not click for them.
- Show the tokens, cost and time of the run in AIMEBU.

## Fallbacks
| If | Then |
|---|---|
| The agent is slow or stuck | Show the rehearsal PR for the same step |
| A gate check fails live | Read the reason aloud. Last resort: `approve.sh disable <check>`, then `enable` it right after |
| `gate` is not connected in `/mcp` | Check T1 is running; for the sandbox, the firewall rule from `setup.sh` |
| Deploy fails | `make run` on the laptop, click on the projector, skip the QR code |
| Network fails | Mobile hotspot, then the rehearsal video |

## Before the day
- [ ] Merge order above done; check image rebuilt with Chromium.
- [ ] `scripts/setup.sh --check` is clean; `approve.sh checks` shows every check on.
- [ ] Chromium installed where the agent runs (otherwise `make ui` skips).
- [ ] `scenarios/health.feature` is on the project branch (needed for the shield).
- [ ] Empty Linear project; no old `ticket-*` branches.
- [ ] Full rehearsal recorded on video; rehearsal PRs kept as fallbacks.
- [ ] Deploy path decided: who deploys, with which token, how to roll back.
