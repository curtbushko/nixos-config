# node entry-point routing

Follow [ownership commands](../../../agent-contracts/USAGE.md) and the canonical
[delivery coordinator](../../delivery-coordinator/SKILL.md). This entry point does
not create another coordinator or track skill agents in the dispatcher.

The coordinator dispatches `node-developer` and separate
`node-code-reviewer`/`node-test-reviewer` in fresh assigned contexts,
plus all materially affected language pairs and triggered specialists. Use typed
commands, immutable input/candidate references and bounded resources. Only the
coordinator evaluates results, integrates and accepts tasks. Direct workers use
`agent-work`; no nested teams, manual state JSON or schema versions.

Inspect/reconcile existing work rather than automatically relaunching or migrating it.
Code/model validation does not authorize configuration activation or deployment.
