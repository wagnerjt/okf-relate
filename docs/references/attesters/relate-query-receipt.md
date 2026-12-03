---
type: "Playbook"
title: "Relate read-query receipt attester contract"
description: "Defines deterministic checks for receipts produced by the graph-query executor."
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

This document specifies an attester contract; it is not an implemented
attester. A compatible attester must be deterministic and must not use an LLM.

## Checks

For a receipt to pass, the attester should verify that:

1. The computation is a known draft or approved concept and the query digest
   matches its exact `# Computation` text.
2. The receipt contains an execution identifier and exactly the declared
   parameter names, with required values present and types valid.
3. The result is a collection of rows with the aliases and value types
   expected by that computation.
4. The execution was performed by the approved Relate executor against the
   requested bundle.

A passing receipt attests that the sanctioned query was executed with the
declared inputs and that its output has the expected shape. It does not prove
that the graph contents are correct. These checks and the receipt format
remain to be implemented.

## Related concepts

- [Relate Cypher executor](/references/executors/relate-cypher.md)
- [Draft graph query computations](/computations/graph/index.md)
