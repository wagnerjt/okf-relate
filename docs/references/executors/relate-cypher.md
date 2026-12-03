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

This document specifies an executor contract; it is not an implemented
executor. A compatible executor must select a reviewed Attested Computation,
execute only its fixed Cypher text, bind only its declared parameters, and
return a receipt. It must not accept caller-supplied query text or interpolate
parameter values into Cypher.

## Receipt

The receipt fields declared by each computation are:

- `execution_id`: identifier for the Relate query execution.
- `query_hash`: digest of the exact computation text that was executed.
- `parameters`: the names and values bound for this execution.
- `result`: the returned rows, preserving the computation's output aliases.

The executor must reject missing required parameters, undeclared parameters,
and parameters with incompatible types. `bundleId` is required for all
contracts and must identify the target bundle. The receipt format and
execution mechanism remain to be implemented.

## Related concepts

- [Read-query receipt attester](/references/attesters/relate-query-receipt.md)
- [Draft graph query computations](/computations/graph/index.md)
