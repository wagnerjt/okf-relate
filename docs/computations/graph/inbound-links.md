---
type: "Attested Computation"
title: "Find inbound links"
description: "Lists concepts in one bundle that link to a selected concept."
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
MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(source:Concept)-[:LINKS_TO]->(c:Concept {conceptKey: $conceptKey})
RETURN source.conceptId AS conceptId, source.title AS title
ORDER BY conceptId
LIMIT 25
```
