# Compatibility fixtures only

These are the five former generic YAML definitions, moved from
`modules/home/llm/workflows/`. They are not runtime resources or template inputs.
The live definitions are Go struct values in `../../builtin*.go`.

Tests compare their serialized content against the typed definitions to ensure
that existing version-1 snapshots retain exactly the same meaning and digest.
Changing live workflow semantics requires a new version, not editing these fixtures.
