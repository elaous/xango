# Plan: restore knowledge graph integrity

## Problem

The first full `graphify` build produced 2195 nodes and 5572 edges, with these integrity gaps:

- 497 dangling-endpoint edges (about 8% of 5944 extracted edges)
- 289 collapsed same-endpoint edges
- 11 self-loops
- 160 communities, with cohesion between 0.05 and 0.10 in the largest ones

These counts come from the pre-filter build log, so they MUST NOT be expected to reproduce from the committed `graph.json`.

`graphify callers` and `graphify query` MAY silently miss relationships until this is fixed.

## Cause (unverified)

- Doc subagent chunk 3 emitted bare IDs (`xango_render`, `domrt`) instead of `{stem}_{entity}`, so they cannot match AST node IDs.
- Each Web API method is a separate node, which fragments communities.

`xango.Node` bridging every renderer is intended design and is out of scope.

## Steps

1. Break the dangling edges down by source chunk and target prefix (`go_pkg_*`, bare doc IDs, AST IDs). This MUST precede any fix.
2. Map bare doc IDs to the matching AST node IDs and merge duplicates in a post-processing script. Re-extraction of chunk 3 with the ID rule enforced MAY replace the script.
3. Drop edges to external-package targets, or add stub nodes for them.
4. Collapse per-method Web API nodes into one node per type.
5. Run `graphify update .` and compare the health check against the baseline.
6. Verify with `graphify callers Node`, then label the remaining communities.

## Acceptance

- Dangling-endpoint edges MUST fall below 1% of edges.
- Community count SHOULD fall below 80.
- The ID reconciliation script SHOULD NOT become a skill until it has been needed twice.
