# Draft Story files

`to-stories` produces multiple draft Story files; `write-story` produces one.
Resolve `.workflow/stories/<KEY>.yaml` against the supplied project root, not the
skill's installation directory or an incidental shell directory. Respect an
explicitly assigned output scope. Preserve occupied files and stable keys; use
supplied keys or the project's independent-key convention, not dotted child keys.

Each file is one plain YAML work-item object using the fields in
[work-item.template.yaml](work-item.template.yaml), with `issuetype: Story` and
`parent` identifying the approved Epic. The schema descriptor's `record`, `fields`,
`issueTypes`, `linkTypes` and `statusCategories` keys are not part of a Story file.
Do not add workflow-run, actor, execution or process metadata.

Example `.workflow/stories/APP-20.yaml`:

```yaml
key: APP-20
issuetype: Story
parent: APP-1
summary: Run the greeting CLI
description: |-
  Implement the greeting command from APP-1 / REQ-1.
  No deployment or additional CLI flags are in scope.
status: To Do
acceptanceCriteria:
  - id: AC-1
    description: Running the CLI prints exactly "Hello, world!" followed by a newline and exits successfully.
issuelinks: []
```

Follow [stable task descriptions](WORKER.md#stable-task-descriptions). Keep
`description` task-local: the deliverable, essential constraints/non-goals and
concise references to accepted requirement IDs/design sections. Reference shared
design and skills rather than copying their contents or the parent description.
Put observable criterion definitions in `acceptanceCriteria` and real dependencies
in `issuelinks`, not duplicate descriptions of those fields. Describe any necessary
proposed Sub-task boundaries concisely; distinguish draft scope from actual approval.
`status: To Do` is lifecycle state, not approval.

Execution progress, review findings, repair attempts, handoffs and completion belong
in current workflow results, not amendments to a description or criterion definition.
Do not prepend a new narrative on retry/resume. Only an explicitly approved
requirements change permits editing the description; draft authoring does not
approve that change or authorize rewriting existing records. Keep criterion IDs
stable. Implementation/tests/refactoring belong together in each eventual Sub-task.

Real Story prerequisites use `issuelinks` (`blocks` or `is blocked by`); hierarchy,
presentation order and numeric keys never imply blocking. Describe proposed
Sub-task edges without inventing additional Story barriers or publishing Sub-tasks.

An optional `.workflow/stories/index.md` may link the files and summarize coverage,
dependencies and open questions. It is navigation, not a substitute for Story files
or another authoritative record of status, acceptance criteria or progress.

Parse each YAML file as exactly one object, check its fields against the work-item
schema and its parent against approved Epic context, and check key/criterion
uniqueness and referenced links across the proposed set. Do not use `workflow item
put` as a validation command: it publishes state. Do not initialize a tracker,
import drafts, create runs, launch agents or mark work accepted. Publication is a
separate authorized operator action through `workflow` after approval.

In engine execution, return the created paths in `outputs.storyFiles` (a nonempty
list; exactly one for `write-story`), plus the requested `outputs.result` summary.
Outside managed execution, report those paths without inventing an assignment,
capability or engine result. A Markdown-only output is incomplete.
