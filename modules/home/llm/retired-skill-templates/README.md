# Retired skill templates

These unchanged templates preserve historical workflow payloads after removing
redundant discoverable skill names. This directory is outside `skills/` and
`agent-contracts/`, so provider resources and normal template discovery do not
ship or register these aliases.

Use `go-developer`, `node-developer` and `zig-developer` for coding, and the
corresponding `*-code-reviewer` for code review. Test reviewers and Zig's comment
reviewer remain separate roles. The generic `architecture-reviewer` and Zig's former
compatibility template are historical only. Active `go-architecture-reviewer` and
`node-architecture-reviewer` start at version 1; the real `zig-architecture-reviewer`
starts at version 2, preserving the old alias's immutable version 1 here. They own
separate language architecture scopes, not redirects. Shared review contracts and mistake-pattern
references now live under the canonical code reviewers' `references/` directories.

The existing digest tests retain their original hashes and point here for moved
payloads. These files are historical evidence, not supported dispatch entry points;
do not reintroduce them into discovery to resume a historical run.
