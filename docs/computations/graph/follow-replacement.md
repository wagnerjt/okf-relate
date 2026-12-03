---
type: "Attested Computation"
title: "Follow a replacement"
description: "Finds the replacement concept for a deprecated concept in one bundle."
status: "draft"
runtime: "relate-cypher"
parameters:
  - name: "bundleId"
    type: "string"
    required: true
  - name: "conceptKey"
    type: "string"
    required: true
executor:
  resource: "/references/executors/relate-cypher.md"
  receipt: ["execution_id", "query_hash", "parameters", "result"]
attester:
  resource: "/references/attesters/relate-query-receipt.md"
generated:
  by: "agent/okf-harvester"
  at: "2026-12-03T21:48:22Z"
sources:
  - id: "graph-spec"
    resource: "/graph-spec.md"
    title: "OKF v0.3 Graph Model Specification"
---

# Computation

```cypher
MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(old:Concept {conceptKey: $conceptKey})-[:SUPERSEDED_BY]->(replacement:Concept)
RETURN replacement.conceptId AS conceptId, replacement.title AS title
LIMIT 25
```
