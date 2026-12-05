# Node entry-point routing

Follow the [workflow engine](../../../agent-contracts/ENGINE.md) and canonical
[Director](../../director/SKILL.md). This entry point does not create another
supervisor. Runtime places one Director for one Story; an existing Director
continues its assigned Story rather than launching another.

The Director selects pinned `node-developer`, separate `node-code-reviewer` /
`node-test-reviewer`, other materially affected language pairs and triggered
specialists. The engine expands those bindings into fresh supervised assignments.
Workers read `workflow assignment` and report with `workflow submit FILE`.
The engine owns command checks, source bindings and aggregate acceptance gates.

Use one prepared Story checkout sequentially. Reuse the Story-named Rex session;
create it only when no matching session exists. Each actor gets a separate tab,
not a separate checkout or permission to overlap writes. Explicit replacements get
fresh execution identities while retaining the session and durable workflow evidence.
Unknown writers remain excluded; no automatic takeover, migration or duplicate launch.

Source/model validation does not authorize host activation or deployment.
