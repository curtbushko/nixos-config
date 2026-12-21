# Family Tree Architecture for Go

Follow this architecture when writing Go code. This reference distills the resource
ownership rules in `gofamilytreearchlint/docs/family-tree-linter-design.md` and its
accepted decision register; it does not establish new linter or CLI requirements.

## Ownership and permitted dependencies

The filesystem is the ownership source of truth. A resource is a directory in a
governed resource tree; Go files directly inside it and their definitions belong
to that resource. Child directories are child resources unless classified as
independent packages. Resolve ownership from actual definitions and canonical
paths, not merely import names; aliases and symlinks do not relocate definitions.

- A resource may reference itself and its **immediate children**.
- It must not import/reference an ancestor, sibling, unrelated branch, or a deeper
  descendant that skips an intermediate resource. Calls, type/value references,
  selectors and imports all count—not only runtime calls.
- Top-level governed roots may directly reference other top-level roots. Root A
  may not reference root B's child; A's descendants may not reference B or B's
  descendants. `cmd/` entry points follow this rule, not a blanket exemption.
- Every package physically under the repository-root `pkg/` subtree is global,
  importable from anywhere without an allowlist, including other global packages.
  Global/independent packages must not depend on governed concrete types or
  implementation symbols. Moving code into root `pkg/` deliberately makes it global;
  do not use that move as a routine workaround for a boundary violation.
- A nested directory named `pkg` is not automatically global. `internal/` is a Go
  visibility mechanism, not an FTA classification. Other in-repository packages
  are not external merely because they fall outside a selected resource tree.
- Tests and generated code obey exactly the same ownership boundaries as production
  code. Standard-library and genuinely external packages are separate from governed
  resources.

Permitted edges are a ceiling, not required dependencies: an unused child is valid.
Do not invent calls to make the source graph identical to the directory tree.

## Composition belongs to the parent

```text
internal/platform/
├── platform.go
├── api/api.go
└── server/
    ├── server.go
    └── storage/
        ├── storage.go
        └── postgres/postgres.go
```

Allowed: `platform → api`, `platform → server`, `server → storage`,
`storage → postgres`.

Forbidden: `platform → storage` (skips Server), `api → server` (siblings),
`postgres → storage` (upward).

Let Platform coordinate API and Server. A parent may construct its children and
wire siblings together through concrete values, interfaces or functions. Passing
one child's value into another child's callback in the parent is legitimate
composition; it does not authorize the children to import one another. Prefer
concrete domain types and direct operations; FTA does not require service, manager,
repository or adapter layers, nor does it ban names alone.

## Interface locality

A concrete type must not structurally satisfy an application-defined interface
owned by a **non-immediate ancestor**, even if never assigned to that interface.
Check both value and pointer method sets. Explicit forbidden bindings are a
separate finding, not the only way a violation occurs.

For example, `storage/postgres.DB` may implement `storage.Store`. If an intermediate
`storage/database/` resource exists, its `postgres.DB` may implement Database's
contract but must not also satisfy Storage's interface. Renaming the interface
does not change structural satisfaction.

Satisfying a sibling-owned interface is not itself this ancestor-rule violation;
sibling imports remain prohibited. Standard-library and genuinely external
interfaces are exempt from this locality check. Duplicate application interface
names along an ancestor–descendant path produce a warning; sibling names may match.
Introduce interfaces only for demonstrated needs, not speculative reuse or mocking.

## Implementation and repair procedure

1. Before coding, map affected definitions to directories, identify roots/global
   packages, and trace planned imports, references and interface relationships.
2. Follow the existing parent–child path. Add a real operation at the intermediate
   resource when needed; have the parent perform sibling composition.
3. Recheck all affected edges and value/pointer interface method sets, including
   tests and generated code. Move or merge resources only as a last resort when
   ownership is actually wrong, not to silence a diagnostic.
4. Run the project's architectural check when available alongside its normal Go
   gates. With `gofamilytreearchlint`, normal invocation is
   `gofamilytreearchlint lint` from the repository root; do not require a hand-written
   root manifest. Analyze relevant supported build configurations. Without the
   tool, inspect the boundaries and report that automated enforcement was unavailable.
5. Do not silently refactor an incompatible existing architecture outside the
   authorized scope. Identify the conflicting edge and escalate a necessary
   material scope or contract change; continue safe in-scope work.

## Diagnostics and suppressions

FTA001: skipped generation; FTA002: upward dependency; FTA003: cross-branch dependency;
FTA004: non-immediate-ancestor interface satisfaction; FTA005: explicit forbidden
binding; FTA006: independent/global package dependency on governed implementation.
These hard errors have no exceptions or suppressions.

Only FTA007 (duplicate interface name along ancestry) is suppressible, on the
immediately following declaration:

```go
//familytree:ignore FTA007 -- Separate contracts intentionally share this name.
type Connection interface { /* ... */ }
```

The explanation is required. IDs must be uppercase `FTA` plus exactly three ASCII
digits. Unknown IDs (FTA008), malformed directives/IDs or missing explanations
(FTA009), unused warning suppressions (FTA010), and attempts to suppress known
non-warning rules (FTA011) are unsuppressible errors. Never hide hard failures
through wrapper configuration.

Static analysis establishes resolved source relationships, not a complete runtime
call graph. Do not invent dynamic call targets or claim unperformed verification.
