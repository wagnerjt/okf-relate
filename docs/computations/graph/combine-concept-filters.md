---
type: "Attested Computation"
title: "Combine concept filters"
description: "Filters concepts in one bundle by optional type and tag, required status, and freshness."
status: "draft"
runtime: "relate-cypher"
parameters:
  - name: "bundleId"
    type: "string"
    required: true
  - name: "type"
    type: "string"
    required: false
  - name: "tag"
    type: "string"
    required: false
  - name: "status"
    type: "string"
    required: true
  - name: "includeStale"
    type: "boolean"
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
WHERE ($type IS NULL OR c.type = $type)
  AND ($tag IS NULL OR $tag IN coalesce(c.tags, []))
  AND coalesce(c.status, 'stable') = $status
  AND ($includeStale OR c.staleAfter IS NULL OR c.staleAfter > $now)
RETURN c.conceptId AS conceptId, c.title AS title, c.type AS type,
       c.status AS status, c.staleAfter AS staleAfter
ORDER BY c.conceptId
LIMIT 25
```
