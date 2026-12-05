# Historical ownership implementation audit

> Superseded for runtime retention by the user's current-state/checkbox-only
> correction, `SKILLS-20261128-101050`. This existing source audit is preserved as
> historical project documentation, not current instructions to retain agent logs
> or histories. The shell runtime is now retired under `WORKFLOW-20261203-204414`.
> See the [workflow engine](../modules/home/llm/agent-contracts/ENGINE.md) for current
> operation and the [historical implementation](agent-ownership-implementation.md) for prior evidence.

Evidence recorded at 2026-11-28T07:33:20Z. This is an implementation assessment,
not new requirements, rollout approval or a claim that every planned scenario passed.

## 1. Did it meet every criterion?

**Not every validation clause is established.** The implemented source contracts
were approved and integrated, but that is narrower than all live/model/efficiency
and rollout scenarios. The earlier statement that source work was finished must
not be read as universal product acceptance.

| Scope | Evidence and boundary |
|---|---|
| R01-R04 ownership | Three role-specific commands, generated identity/role checks and separate dispatcher runtime, coordinator authority and direct-work results; deterministic hierarchy/ownership tests and prior independent approval |
| R05-R07/R13 contracts | Common templates, all 54 declarations, aliases, finite-state/guard matrix, typed builders and result validation; contract and skill suites |
| R08-R10 communication/queries/writes | Durable referenced messages/receipts, causal/replay checks, isolated queries, locks/atomic publication and preserved interrupted intent; protocol/fault/lifetime/recovery/action-domain suites |
| R11/R14 delivery | Actual regressions, exact-source independent judgments, frozen checks, native combined integration/history proof and explicit outcome limitations; not merely completed labels or process exits |
| R12 preservation | No active retired-tracker dependency, schema versions, implicit migration or activation; original dirty work and historical artifacts preserved |
| V01/V06/V11-V13/V16 | Parts remain unverified: comparative context/calls/bytes, literal isolation drills, controlled model compliance and historical production recovery. The scanner measurement below closes only a narrow efficiency question |
| V17/T17 | Explicitly gated, unauthorized and not performed. Linux-native/full-host builds and general live-user outcomes are not established either |

The follow-up assessment found no unmet required malfunction in its four scoped
source scenarios. This does not turn the unverified clauses above into passes.

## 2. Concrete waste fixed

### Inbox buffering

`agent_pending_messages` previously rebuilt and serialized an expanding JSON array
for every envelope: quadratic cumulative copying and two parser subprocesses per
file plus a final sort. It now validates each file once, buffers compact envelopes
once and sorts once. One-object/path/symlink checks, ordering, referenced payloads
and fail-closed rejection before emitting paths are preserved.

- Maintained deterministic regression: 12 messages use 13 jq calls, versus authentic
  pre-fix failure at 25. Output order and rejection/preservation behavior are asserted,
  not only subprocess counts.
- Same-host single measurement on an identical 256-envelope fixture: 3.410 seconds
  before, 1.826 seconds after, byte-identical output (about 46% lower elapsed time).
- This is one scanner microbenchmark, not a measured whole-workflow/token/model gain.
  CI uses deterministic behavior/work bounds, not a flaky elapsed-time threshold.

### Formatter traversal and preservation

The recursive formatter entered ignored retained review work. An earlier check
visited 3,408 Nix files; the source-only traversal checks 159 in this checkout.
Worse, formatting could rewrite archived evidence. `task fmt` and the fast format
check now exclude `./.trash`. The exact spelling matters with Alejandra 4.1.0:
plain `.trash` did not exclude `./.trash` traversal in a real disposable experiment.
The maintained test invokes the actual task and proves active source is formatted
while archived evidence remains byte-identical. No active-source gate was removed.

### Execution/review churn

A roughly nine-minute full suite was repeatedly interrupted by five-minute outer
tool deadlines. Fail-closed locks then prevented ordinary result finalization.
Repeated full-suite executions per reviewer and changing bound briefs mid-review
also caused unnecessary work and invalidated identities.

`REVIEWING.md` now explicitly separates bounded message waits from command timeouts,
requires measured command budgets set before dispatch, and explains authentic
exact-source broad-evidence reuse alongside independent narrow checks. Candidate
and combined-integration gates still run; no independent judgment is waived.
The follow-up used long gate budgets and did not duplicate the full suite per reviewer.

## 3. Complexity retained deliberately; residual costs

This is a small workflow/persistence engine, not just three shell wrappers. Durable
intents, receipts, immutable results, finding history and source-bound acceptance
carry real implementation and I/O cost. Removing them to shorten the code would
reintroduce reproduced correctness failures. The buffering fix simplifies an actual
algorithm without adding another cache, daemon, queue, dependency or authority.

The single coordinator index and retained replay/action history still grow with
work; publication is not constant-time and long-lived large runs are not benchmarked.
Shell/jq command startup also remains measurable. No unsupported scale, distributed
exactly-once behavior, OS sandbox or automatic stale-owner recovery is claimed.
Compaction, storage replacement and automatic reconciliation were not smuggled in
as performance fixes.

Another operational limitation remains explicit: a failed check registered in a
review result prevents APPROVED, including an exploratory baseline-only lint probe.
The follow-up preserved cancelled attempts and obtained fresh valid judgments, not
false passes. Use supported public-script lint entry points and keep transparently
out-of-scope diagnostic evidence separate from acceptance checks; never erase or
relabel a recorded failure to force approval. No result-schema/gate-policy weakening
was introduced to avoid this limitation.

Independent supplemental mixed-run/late-malformed/path diagnostics passed. A
nonblocking recommendation to promote more of those diagnostics into maintained
fixtures is retained as advice, not an undisclosed defect or additional gate.

## 4. Verified follow-up delivery

- Prior feature source: `16c1e47586459e12074bea03e722e839fde7f748`.
- Reviewed follow-up: `d8ec02b812de74a7ed37ba253c3dc250647c4ab6`, tree
  `b8bcfb266d800efa116906ab471463a950822b29`.
- Separate current Bash code/test, security, usability and maintenance approvals;
  no Block or Escalate. Nix/Node source and architecture contracts were unchanged;
  those judgments were not invented or relabeled as new reviews.
- Both the candidate and actual combined integration passed full ownership, plan
  and active-source formatting gates. A completed integrated assessment distinguishes
  demonstrated/unmet/unverified outcomes. The coordinator received its receipt and
  positively exited 0; no additional repair delta was necessary.
- Original follow-up files matched the exact approved snapshot. This checkout then
  passed focused efficiency/format-preservation tests, plan checks, native package
  builds/resource smokes and packaged ownership integration, active-source formatting
  and whitespace checks. Isolated full-suite evidence is reused honestly; it is not
  described as another full-suite run in this checkout.

Final coordinator evidence is preserved at
`.trash/agent-efficiency-review.Ym8met/state/coordination/efficiency-review/evidence/summary-92912058-80a5-4299-b598-bcaf81a0c04f`.
The original checkout remains uncommitted. No activation, live-agent replacement,
production migration, forced unlock, destructive cleanup or garbage collection occurred.
