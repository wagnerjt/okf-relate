---
type: "Attested Computation"
title: "Find Attested Computations"
description: "Lists Attested Computation concepts and their declared parameters and local executor, attester, and computation paths in one bundle."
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
MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept {type: 'Attested Computation'})
OPTIONAL MATCH (c)-[:DECLARES_PARAMETER]->(p:Parameter)
WITH c, collect(
  CASE WHEN p IS NULL THEN null
       ELSE {name: p.name, type: p.type, required: p.required}
  END
) AS parameters
OPTIONAL MATCH (c)-[:USES_COMPUTATION]->(computation)
OPTIONAL MATCH (c)-[:HAS_EXECUTOR]->(executor)
OPTIONAL MATCH (c)-[:HAS_ATTESTER]->(attester)
RETURN c.conceptId AS conceptId, c.title AS title,
       c.runtime AS runtime, parameters AS parameters,
       computation.path AS computationPath,
       executor.path AS executorPath, attester.path AS attesterPath
ORDER BY c.conceptId
LIMIT 25
```
