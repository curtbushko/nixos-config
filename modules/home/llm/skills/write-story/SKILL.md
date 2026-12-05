---
name: write-story
description: Use when capturing an agreed conversation as one verifiable Story proposal within an approved Epic.
---

# Capture One Agreed Story

Follow [direct-work ownership](../../agent-contracts/WORKER.md) and your
[workflow template](write-story.template.yaml), [hierarchy](../../agent-contracts/HIERARCHY.md)
and [Story-file contract](../../agent-contracts/STORY-FILES.md).
Capture one coherent draft Story work-item file under the human-owned Epic, not a
whole Epic or implementation dump; use `to-stories` for multiple Story files.

1. Read the agreed conversation and referenced approved requirements/design. Preserve
   accepted decisions, stable requirement IDs, approval sources and explicit non-goals.
2. Extract the task-local deliverable/constraints, concrete acceptance criteria,
   files/interfaces and verification. Follow [stable task descriptions](../../agent-contracts/WORKER.md#stable-task-descriptions):
   reference shared design/skills rather than copying them. Progress, review findings,
   repairs and handoffs belong in workflow results, never description amendments.
3. Identify producer/consumer prerequisites and parallelization boundaries. Do not
   infer dependencies from numbering or duplicate progress as body checkboxes.
4. Preserve occupied artifact paths and existing evidence. New requirements remain
   proposals; obtain approval only for consequential unresolved scope, not settled work.
5. Write exactly one plain YAML work-item object at project-root
   `.workflow/stories/<KEY>.yaml`, using `work-item.template.yaml` fields: key,
   Story issuetype, Epic parent, summary, description, status, structured
   acceptanceCriteria and issuelinks. Respect assigned output scope; do not
   overwrite occupied files or renumber existing keys.
6. Parse/check it against the Story-file contract and approved Epic context. A
   Markdown explanation or index is optional, never a replacement for the Story file.
7. Report its path. In managed execution return a one-element `outputs.storyFiles`
   list and `outputs.result` through the assigned reporting protocol; execute only
   bound checks. Outside managed execution, report the artifact without inventing
   engine context. Writing the draft does not import, publish or approve it. The
   operator imports approved records through `workflow`; the engine enforces hierarchy and dependencies.

Do not initialize collections, create raw record JSON, invent schema versions,
launch agents or accept Sub-tasks. Specific criteria are useful; vague "add tests" items
are not. Each eventual Sub-task includes its own test/implementation/refactoring loop.
