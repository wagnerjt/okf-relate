---
type: "Playbook"
title: "Relate Cypher query executor contract"
description: "Defines the expected behavior and receipt for executing a draft graph-query computation against Relate."
status: "draft"
generated:
  by: "agent/okf-harvester"
  at: "2026-12-03T21:48:22Z"
sources:
  - id: "graph-spec"
    resource: "/graph-spec.md"
    title: "OKF v0.3 Graph Model Specification"
---

# Purpose

The MCP App exposes the `run_attested_computation` tool for the embedded graph
computation concepts. It selects a computation by exact ID or title, executes
only its fixed Cypher text, binds only its declared parameters, and never
accepts caller-supplied query text. The tool automatically binds `bundleId` to
the loaded bundle and rejects missing required or undeclared parameters.

## Receipt

The tool returns these receipt fields:

- `execution_id`: random identifier for this execution.
- `query_hash`: SHA-256 digest of the exact Cypher text that was executed.
- `parameters`: the names and values bound for this execution.
- `result`: returned column names and rows, preserving the computation's output aliases.

Before execution, the tool uses Relate `EXPLAIN` and refuses queries that are
not classified as reads. Query parameters are bound through Relate's
parameter API; values are never interpolated into the query text. The
deterministic receipt attester remains to be implemented, so the returned
receipt is execution evidence, not an attestation.

## Related concepts

- [Read-query receipt attester](/references/attesters/relate-query-receipt.md)
- [Draft graph query computations](/computations/graph/index.md)
