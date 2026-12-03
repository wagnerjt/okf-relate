---
type: "Attested Computation"
title: "Filter stale concepts"
description: "Lists concepts whose expiration time has passed as of a supplied UTC time."
status: "draft"
runtime: "relate-cypher"
parameters:
  - name: "bundleId"
    type: "string"
    required: true
  - name: "now"
    type: "datetime"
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
MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept)
WHERE c.staleAfter IS NOT NULL AND c.staleAfter <= $now
RETURN c.conceptId AS conceptId, c.title AS title, c.staleAfter AS staleAfter
ORDER BY c.conceptId
LIMIT 25
```
