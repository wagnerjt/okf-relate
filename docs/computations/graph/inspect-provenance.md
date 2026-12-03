---
type: "Attested Computation"
title: "Inspect concept provenance"
description: "Lists provenance records and any resolved concept targets for a concept in one bundle."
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
MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept {conceptKey: $conceptKey})-[:DERIVES_FROM]->(s:SourceRecord)
OPTIONAL MATCH (s)-[:RESOLVES_TO]->(target:Concept)
RETURN s.id AS sourceId, s.title AS sourceTitle, s.resource AS resource,
       s.author AS author, target.conceptId AS targetConceptId
LIMIT 25
```
