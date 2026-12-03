---
type: "Attested Computation"
title: "Find unverified concepts"
description: "Lists bundle concepts with no current verification event."
status: "draft"
runtime: "relate-cypher"
parameters:
  - name: "bundleId"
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
MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept)
WHERE NOT EXISTS {
  MATCH (c)-[:HAS_VERIFICATION]->(v:Verification)
  WHERE c.generatedAt IS NULL OR v.at >= c.generatedAt
}
RETURN c.conceptId AS conceptId, c.title AS title
ORDER BY c.conceptId
LIMIT 25
```
