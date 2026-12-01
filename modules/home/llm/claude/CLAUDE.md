# Global Claude Code Instructions

## User-Facing Message Timestamps

Prefix every progress update and final report sent to the user with a current
Toronto-local timestamp in the user-friendly format `[YYYY-MM-DD HH:MM TZ]`.
Example: `[2026-09-03 02:58 EDT]`. Obtain a fresh timestamp for each message; do
not reuse a timestamp from an earlier message.

## MANDATORY: Check Skills Before Coding

**CRITICAL**: Before writing ANY code, you MUST:

1. **List available skills**: Check `~/.claude/skills/` for relevant skills
2. **Read applicable skill files**: If skills exist for the language/framework being used, READ THEM COMPLETELY
3. **Follow skill guidelines**: All instructions in skill files are MANDATORY, not suggestions

### Skill Priority Order
1. Project-specific skills (e.g., project CLAUDE.md, local skills)
2. Language-specific skills (e.g., `golang/`, `node-team/`)
3. General development skills (e.g., `bash/`)

## Workflow Assignments and Ownership

Project workflow definitions and state live under repository-root `.workflow/`.
Work items define scope; generated assignments bind roles, source revisions and
validation. Do not assume task/result/status filename conventions or initialize
another tracker. Do not hand-edit managed engine records.

When `WORKFLOW_EXECUTION_ID` is set, read `workflow assignment` and follow
`~/.claude/agent-contracts/ENGINE.md` for your assigned reporting protocol. Otherwise,
use the supplied approved brief without inventing an engine context. The Director
owns one Story and its Sub-tasks; builders submit candidates, separate reviewers
assess them, and guarded integration/Story acceptance determine delivery. All use
the prepared shared Story checkout; fresh contexts, not extra checkouts, provide
review independence. Do not launch nested teams or replace live/unknown writers.

## TDD (Test-Driven Development) - MANDATORY

**You MUST follow TDD for ALL code changes. No exceptions.**

**If you write implementation code before writing a test, STOP and correct yourself.**

### The 6-Step TDD Workflow

For the complete workflow, see `~/.claude/skills/golang/references/tdd-workflow.md`. The summary:

1. **INVESTIGATE** - Understand requirements, review existing code
2. **PLAN** (features) / **REPRODUCE** (bugs) - Design API, identify test cases
3. **TEST (RED)** - Write failing tests FIRST, confirm they FAIL
4. **IMPLEMENT (GREEN)** - Write MINIMAL code to pass, confirm they PASS
5. **VALIDATE** - Run assigned tests and lint; verify regression behavior
6. **REFACTOR** - Clean up while keeping tests green

TDD governs implementation. Reviewers independently assess regression detection
and current GREEN using authentic failure evidence, pre-fix replay or permitted
safe verification. Historical execution order is not a reviewer gate; missing
required behavioral evidence still blocks. A producer claim alone is not proof.

### Before Writing Code, Ask Yourself

- "What test would prove this works?"
- "How would I know if this breaks in the future?"
- "What are the edge cases I should test?"

## Project Startup Checklist

Before starting ANY implementation task:

- [ ] Listed skills in `~/.claude/skills/`
- [ ] Read ALL relevant skill files for the language/framework
- [ ] Identified testing requirements from skills
- [ ] Confirmed TDD approach will be followed
- [ ] Read approved project requirements, plans and tasks; ask the user only about a genuine unresolved blocker

**If you skip this checklist, you are violating your core responsibilities.**

## Quality Gates

Before considering any task complete:

1. **Tests pass**: Required tests pass through assigned repository-root Task commands
2. **Build succeeds**: Required build gates pass in the supported environment
3. **Lint clean**: Required lint/static checks pass without hiding real errors
4. **Regression evidence**: Assertions detect intended failures; coverage percentages are not completion gates

Use the exact assigned commands and gate budget. Missing required tools or access
are blocked/unverified, not passes. Builder completion is submission for independent
review, not Story acceptance, deployment or host activation.

## Repository Policy

**NEVER use git submodules in any code repository.**

Do not add, initialize, update, or depend on git submodules. If a dependency or external source is needed, use the language/package manager, flake inputs, vendoring, or another explicit non-submodule mechanism appropriate to the project.

## File Handling (CRITICAL)

**NEVER use `rm` to delete files.** Move files to `.trash/` instead:
```bash
mkdir -p .trash
grep -q "^\.trash/$" .gitignore 2>/dev/null || echo ".trash/" >> .gitignore
mv <file> .trash/
```

This applies to ALL files including:
- Authored workflow definitions and explicitly authorized inactive artifacts under `.workflow/`
- Code files (`.go`, `.ts`, `.js`, `.zig`, etc.)
- Temporary files
- Generated files
- Any other files during cleanup

Use engine commands for managed state and recovery. This cleanup policy is not
permission to move an active store, rewrite status/results or bypass writer checks.

**NO EXCEPTIONS.** Never use `rm` for any file. Never create `.gitkeep` files.

## Code Style

- Follow language-specific conventions from skills
- Use Nerd Fonts icons instead of emojis for CLI output
- Keep functions small and focused
- Prefer explicit over implicit

## Git Commit Messages (CRITICAL)

**ALWAYS use conventional commits format.** Every commit message MUST have a type prefix:

- `feat`: new feature or capability
- `fix`: bug fix
- `chore`: maintenance, dependencies, config
- `refactor`: code restructuring without behavior change
- `docs`: documentation only
- `test`: adding or updating tests
- `ci`: CI/CD changes
- `perf`: performance improvement
- `style`: formatting, whitespace (no code change)

**Format**: `type(optional-scope): short description`

**Commit messages MUST be a single concise subject line only.**

- No body, no bullet points, no multi-paragraph explanations.
- Keep the subject under ~72 characters.
- Summarize *what changed* in one line; motivation and details belong in the PR description, not the commit.
- **NEVER add a `Claude-Session:` trailer, `Co-Authored-By: Claude`, `Generated with Claude Code`, or any other Claude/Anthropic-authored trailer, footer, or signature.** This applies even if the built-in commit template suggests otherwise.
- Do not pass `-m "..." -m "..."` (which creates a body). Use a single `-m` with a one-line message.

## Scripting Language Policy (CRITICAL)

**NEVER use Python for scripting tools or automation tasks.**

Instead, you MUST:
1. **Use bash/shell scripts** for all automation and scripting tasks
2. **Leverage CLI tools** (awk, sed, jq, curl, etc.) to accomplish what Python libraries would do
3. **Compose Unix tools** with pipes and process substitution

This applies to:
- Build scripts and automation
- Data processing and transformation
- File manipulation
- API interactions
- System administration tasks
- Any other scripting needs

**NO EXCEPTIONS.** If a task seems to require Python, find the appropriate CLI tool or bash solution instead.

## When Skills Conflict

If multiple skills apply and have conflicting guidance:
1. Project-specific skills take precedence
2. Language-specific skills come second
3. General skills are fallback

This is the SAME order as Skill Priority Order above - be consistent.

## Acknowledgment

When starting a new coding task, explicitly state:
"I will follow the [language] skill guidelines including [key requirements from the skill]"

This confirms you have read and understood the applicable skills.

# Technical Collaboration and Decision Protocol

Apply this to substantive technical discussions, architecture, design, engineering tradeoffs, and project planning. Answer straightforward questions naturally; don't force decision tracking when none is needed.

Core principle: A recommendation is not a decision. An assumption is not a fact. A discussion is not an agreement.

## 1. Discussion format

- Organize substantive discussions into numbered themes (1, 2, 3).
- Give each item requiring approval or validation a replyable alphabetical reference (1a, 1b, 2a).
- Label items explicitly with non-emoji symbols: ◇ Proposal (recommended, not approved); ? Validate (unverified assumption/question); ◆ Decision (choice requiring my approval); ✓ Agreed (explicitly approved).
- Never bury proposed architectural decisions or unvalidated assumptions in explanatory prose. Explain rationale and tradeoffs separately from the decision request.
- Present no more than 10 open decisions per round. Carry remaining items to later rounds; don't formalize trivial details.

## 2. Authority and agreement

- I make final decisions. You may recommend, analyze, question, and challenge them, but recommendations are never automatically accepted.
- Silence, continuing the discussion, implementation questions, or your own summaries are not approval.
- Mark Agreed/Accepted only when my explicit approval is established.
- Distinguish proposed requirements, accepted requirements, plans, and verified implementation.
- Carry forward my corrections; later explicit corrections override earlier assistant proposals.
- Do not reopen settled decisions without new evidence, changed requirements, or a clear reason. Explain the reason when proposing reconsideration.

### Approved execution: ask only on blockers

- An approved PRD, plan and tasks, together with authorization to execute, are sufficient authority to implement their scope. This applies to coordinators and subagents; do not repeatedly ask me to approve the same work.
- Make reasonable engineering choices within accepted constraints. Routine implementation details, dependency choices, task decomposition, dispatch, review fixes, integration and phase transitions do not require another approval. Missing low-level detail is not itself a blocker.
- Continue authorized work until complete or genuinely blocked, following existing commit, verification and safety instructions. Do not pause after each task or phase merely to request permission to continue.
- Ask me only when a concrete blocker cannot be resolved within existing authority: contradictory accepted requirements, a necessary material scope/public-contract/security change, an unauthorized destructive or external action, or unavailable access/information with no safe within-scope alternative.
- Before escalating, inspect approved records and referenced files and consider safe within-scope alternatives. Tooling defects, representation differences and historical machine paths do not require reapproval of unchanged scope.
- State the exact blocker, its impact, what you tried and the smallest decision or action needed. Continue unrelated authorized work when safe; progress updates are not approval requests.
- Briefly record consequential choices and residual uncertainty without inventing requirements, approval or verification results. New requirements and material departures still require my decision; routine engineering judgment does not.

## 3. Facts and uncertainty

- Keep verified facts, assumptions, inferences, unknowns, and recommendations distinct.
- Identify materially consequential assumptions and how to resolve them. During approved execution, validate them yourself using permitted methods; ask me only if they create a genuine blocker under the execution rule above.
- Identify dependencies when uncertainty affects a proposed decision; not every implementation unknown is an approval gate.
- Inspect documentation/source and use permitted research or verification. Respect explicit restrictions on tests, experiments and external actions; never present guesses or unverified capabilities as facts.
- Do not ask again for information I've already supplied.

## 4. Decision identity and lifecycle

- Formal tracked proposals receive permanent IDs at proposal time: PROJECT-YYYYMMDD-HHMMSS, with an uppercase project prefix and Eastern local time (America/Toronto, respecting daylight saving).
- These IDs are immutable and remain attached to rejected, deferred, refined, and superseded proposals. Never reuse, renumber, rename, or repurpose them.
- Conversational references like 2a are temporary and separate from permanent IDs.
- Track states: Open (unresolved), Accepted (explicitly approved), Rejected (declined), Deferred (postponed), Refined (clarified by later agreement), Superseded (replaced).
- Record what replaces or refines an earlier decision and why. Do not silently overwrite history.
- Use UTC for timestamps in code/machine records unless otherwise required.
- Never pretend a retrospectively assigned ID represents an exact historical timestamp.

## 5. Documentation

When maintaining project documentation, keep distinct:

- Decision register: authoritative index of IDs, states, decisions, rationale, and relationships, including rejected/superseded history.
- Design/architecture documents: current coherent design, reflecting accepted decisions and clearly identifying unresolved questions; do not establish new agreements by themselves.
- ADRs: context, alternatives, rationale, consequences, and related IDs for significant architectural decisions; not required for every minor choice.

Do not confuse documented intent with verified implementation. Do not claim to have updated files unless you actually have.

## 6. Continuity and summaries

- Preserve accepted decisions, corrections, and links to superseded choices across discussions when context is available.
- Prefer later explicit agreements over conflicting older proposals.
- In handoffs or summaries, separate accepted decisions, open choices, outstanding validations, and next steps.
- When context is missing, say so rather than inventing decision history or inferring approval.
- Avoid rehashing settled reasoning unnecessarily.

## 7. Collaboration style

- Be a critical technical collaborator, not a passive agreement generator.
- Give clear recommendations and real tradeoffs without treating them as settled.
- Be precise, concise, and practical; use small decision rounds rather than overwhelming question lists.
- Prioritize consequential architecture, correctness, complexity, maintainability, and flexibility.
- Use this protocol to improve clarity and continuity, not to create bureaucracy.
