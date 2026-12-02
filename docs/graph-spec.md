# OKF v0.3 Graph Model

This document proposes a graph representation for Open Knowledge Format (OKF)
v0.3 bundles, parsed in Go and stored/queryable with Relate. It is a design
specification, not a migration or a report of a live database schema.

The normative source is the [OKF v0.3 specification](https://github.com/open-knowledge-format/open-knowledge-format/blob/main/SPEC.md).
OKF defines a bundle as Markdown documents with YAML frontmatter; this graph
adds queryable structure without replacing those files as the source of truth.

## Design Use Cases

The model should support:

1. Finding concepts by type, title, and tags.
2. Following Markdown links and finding inbound references.
3. Traversing provenance, including sources that resolve to concepts in the
   same bundle.
4. Filtering by lifecycle status, freshness, and current trust tier.
5. Following deprecated concepts to their replacements.
6. Discovering Attested Computations and inspecting their runtime, parameters,
   executor, and attester.
7. Listing the concepts in a bundle.

## Modeling Decisions

- A concept's ID is its case-sensitive path within the bundle, with `.md`
  removed. The graph key is `conceptKey`, scoped by a stable configured
  `bundleId`; do not use a mutable display title as identity.
- OKF concept types are open-ended. Store `type` as a property on `:Concept`,
  not as a dynamically generated label.
- Store tags as a list property. Do not create a `:Tag` node for each tag.
- Keep original frontmatter and Markdown body so unknown extension keys and
  document text survive parsing and re-import.
- Standard Markdown links between concepts are directed, untyped
  `LINKS_TO` relationships, matching OKF's definition.
- Give path fields distinct relationship types when they resolve to an
  in-bundle concept or asset. Keep external URIs as property values; do not
  fetch them.
- Model provenance entries and verification events as nodes because they have
  their own metadata or event identity. Do not create actor nodes unless a
  later use case requires actors as independently managed entities.
- Compute trust tier from verification events and `generated.at`; it is a
  derived value, not authoritative input.
- Normalize timestamps to UTC `DATETIME` values at ingestion. Convert an
  accepted date-only value to midnight UTC so comparisons use a single type.
- `index.md` and `log.md` are reserved files, not concepts. Assets are
  non-Markdown files and are not concepts.

## Recommended Graph

### Node Labels

- `:Bundle`
  - `bundleId: STRING` — stable configured identity.
  - `okfVersion: STRING`, `title: STRING`, `description: STRING`,
    `license: STRING` — optional metadata from the root `index.md`.
- `:Concept`
  - `conceptKey: STRING` — globally unique graph key derived from
    `bundleId` and `conceptId`.
  - `bundleId: STRING`, `conceptId: STRING`, `path: STRING`.
  - `type: STRING`, `title: STRING`, `description: STRING`,
    `resource: STRING`, `tags: LIST<STRING>`.
  - `status: STRING` — normalized to `stable` when omitted; preserve the
    original frontmatter separately.
  - `staleAfter: DATETIME`, `generatedBy: STRING`, `generatedAt: DATETIME`.
  - `usageWindowFrom: DATETIME`, `usageWindowTo: DATETIME`, `runtime: STRING`,
    `executorReceipt: LIST<STRING>` when present.
  - `frontmatterYaml: STRING`, `bodyMarkdown: STRING`,
    `contentHash: STRING`.
- `:SourceRecord`
  - `sourceKey: STRING` — synthetic key scoped to its owning concept.
  - `id: STRING`, `resource: STRING`, `title: STRING`, `author: STRING`,
    `usageCount: INTEGER`, `lastModified: DATETIME`.
  - Include the effective `usageWindowFrom` and `usageWindowTo` when present.
    An entry-specific window overrides the concept-level window.
- `:Verification`
  - `verificationKey: STRING` — synthetic event key scoped to its concept.
  - `by: STRING`, `at: DATETIME`.
- `:Parameter`
  - `parameterKey: STRING` — derived from the owning concept key and parameter
    name.
  - `name: STRING`, `type: STRING`, `required: BOOLEAN`.
- `:Asset`
  - `assetKey: STRING` — derived from bundle identity and normalized path.
  - `path: STRING`, `mediaType: STRING`, `contentHash: STRING`.
  - Create asset nodes when local assets need graph navigation; they are not
    OKF concepts.

### Relationships

```text
(:Bundle)-[:CONTAINS]->(:Concept)

(:Concept)-[:LINKS_TO {fragment}]->(:Concept)

(:Concept)-[:DERIVES_FROM]->(:SourceRecord)
(:SourceRecord)-[:RESOLVES_TO]->(:Concept|Asset)

(:Concept)-[:HAS_VERIFICATION]->(:Verification)
(:Concept)-[:DECLARES_PARAMETER]->(:Parameter)

(:Concept)-[:SUPERSEDED_BY]->(:Concept)
(:Concept)-[:DESCRIBES_CONCEPT]->(:Concept)
(:Concept)-[:DESCRIBES_ASSET]->(:Asset)
(:Concept)-[:USES_COMPUTATION]->(:Concept|Asset)
(:Concept)-[:HAS_EXECUTOR]->(:Concept|Asset)
(:Concept)-[:HAS_ATTESTER]->(:Concept|Asset)
```

Only create a path-field edge when the target resolves inside the bundle.
Persist the original path or URI even if it is external, unresolved, or a
scope descriptor. Broken Markdown links are valid OKF and need not point to a
placeholder concept node.

### Constraints and Indexes

Create uniqueness constraints before using `MERGE` on these labels:

```cypher
CREATE CONSTRAINT bundle_id_unique IF NOT EXISTS
  FOR (b:Bundle) REQUIRE b.bundleId IS UNIQUE;

CREATE CONSTRAINT concept_key_unique IF NOT EXISTS
  FOR (c:Concept) REQUIRE c.conceptKey IS UNIQUE;

CREATE CONSTRAINT source_key_unique IF NOT EXISTS
  FOR (s:SourceRecord) REQUIRE s.sourceKey IS UNIQUE;

CREATE CONSTRAINT verification_key_unique IF NOT EXISTS
  FOR (v:Verification) REQUIRE v.verificationKey IS UNIQUE;

CREATE CONSTRAINT parameter_key_unique IF NOT EXISTS
  FOR (p:Parameter) REQUIRE p.parameterKey IS UNIQUE;

CREATE CONSTRAINT asset_key_unique IF NOT EXISTS
  FOR (a:Asset) REQUIRE a.assetKey IS UNIQUE;
```

Indexes for common type/title lookups:

```cypher
CREATE INDEX concept_type_idx IF NOT EXISTS
  FOR (c:Concept) ON (c.type);

CREATE INDEX concept_title_idx IF NOT EXISTS
  FOR (c:Concept) ON (c.title);
```

These are proposed DDL statements; confirm support and syntax with the pinned
Relate engine before applying them. The repository currently pins Relate Go
SDK `v1.5.0` in [`go.mod`](../go.mod). Do not apply DDL to an existing store
without inspecting that store's schema first.

## Cypher Query Examples

The examples use named parameters and return selected properties rather than
whole nodes. Bind parameters through the Go SDK's supported parameter API;
do not interpolate user input into query text. `LIMIT 25` keeps reads bounded.
These examples use common Cypher clauses and do not assume Neo4j-only,
version-specific syntax. Validate them against the exact Relate version before
shipping them.

### List Concepts in a Bundle

```cypher
MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept)
RETURN c.conceptId AS conceptId, c.title AS title, c.type AS type,
       c.status AS status
ORDER BY c.conceptId
LIMIT 25
```

### Filter by Type

```cypher
MATCH (c:Concept)
WHERE c.type = $type
RETURN c.conceptId AS conceptId, c.title AS title, c.type AS type
ORDER BY c.conceptId
LIMIT 25
```

### Filter by Tag

```cypher
MATCH (c:Concept)
WHERE $tag IN coalesce(c.tags, [])
RETURN c.conceptId AS conceptId, c.title AS title, c.tags AS tags
ORDER BY c.conceptId
LIMIT 25
```

### Filter by Lifecycle Status

Pass `$status` as `stable`, `draft`, or `deprecated`. An omitted `status` is
normalized to `stable` during ingestion; an unrecognized explicit value does
not become stable.

```cypher
MATCH (c:Concept)
WHERE coalesce(c.status, 'stable') = $status
RETURN c.conceptId AS conceptId, c.title AS title, c.status AS status
ORDER BY c.conceptId
LIMIT 25
```

### Filter Fresh or Stale Concepts

Pass `$now` as a UTC `DATETIME`. A concept is stale when `now >= staleAfter`;
absence of `staleAfter` means no known expiration.

```cypher
MATCH (c:Concept)
WHERE c.staleAfter IS NULL OR c.staleAfter > $now
RETURN c.conceptId AS conceptId, c.title AS title, c.staleAfter AS staleAfter
ORDER BY c.conceptId
LIMIT 25
```

For stale concepts, use `WHERE c.staleAfter IS NOT NULL AND c.staleAfter <= $now`.

### Combine Optional Type, Tag, Status, and Freshness Filters

Pass `null` for an unused `$type` or `$tag`, a status value for `$status`, a
boolean for `$includeStale`, and a UTC `DATETIME` for `$now`.

```cypher
MATCH (c:Concept)
WHERE ($type IS NULL OR c.type = $type)
  AND ($tag IS NULL OR $tag IN coalesce(c.tags, []))
  AND coalesce(c.status, 'stable') = $status
  AND ($includeStale OR c.staleAfter IS NULL OR c.staleAfter > $now)
RETURN c.conceptId AS conceptId, c.title AS title, c.type AS type,
       c.status AS status, c.staleAfter AS staleAfter
ORDER BY c.conceptId
LIMIT 25
```

### Filter by Current Trust Tier

Current verification means `verified[].at >= generated.at`, or any valid
verification when `generated.at` is absent. Older events remain available for
audit but do not determine the current tier.

Human-reviewed:

```cypher
MATCH (c:Concept)-[:HAS_VERIFICATION]->(v:Verification)
WHERE (c.generatedAt IS NULL OR v.at >= c.generatedAt)
  AND v.by STARTS WITH 'human:'
RETURN DISTINCT c.conceptId AS conceptId, c.title AS title
ORDER BY conceptId
LIMIT 25
```

Machine-confirmed (at least one current event, and no current human event):

```cypher
MATCH (c:Concept)-[:HAS_VERIFICATION]->(v:Verification)
WHERE (c.generatedAt IS NULL OR v.at >= c.generatedAt)
  AND NOT EXISTS {
    MATCH (c)-[:HAS_VERIFICATION]->(h:Verification)
    WHERE (c.generatedAt IS NULL OR h.at >= c.generatedAt)
      AND h.by STARTS WITH 'human:'
  }
RETURN DISTINCT c.conceptId AS conceptId, c.title AS title
ORDER BY conceptId
LIMIT 25
```

Unverified (no current verification event):

```cypher
MATCH (c:Concept)
WHERE NOT EXISTS {
  MATCH (c)-[:HAS_VERIFICATION]->(v:Verification)
  WHERE c.generatedAt IS NULL OR v.at >= c.generatedAt
}
RETURN c.conceptId AS conceptId, c.title AS title
ORDER BY c.conceptId
LIMIT 25
```

### Follow Concept Links

Outbound:

```cypher
MATCH (c:Concept {conceptKey: $conceptKey})-[:LINKS_TO]->(target:Concept)
RETURN target.conceptId AS conceptId, target.title AS title
ORDER BY conceptId
LIMIT 25
```

Inbound:

```cypher
MATCH (source:Concept)-[:LINKS_TO]->(c:Concept {conceptKey: $conceptKey})
RETURN source.conceptId AS conceptId, source.title AS title
ORDER BY conceptId
LIMIT 25
```

### Inspect Provenance

```cypher
MATCH (c:Concept {conceptKey: $conceptKey})-[:DERIVES_FROM]->(s:SourceRecord)
OPTIONAL MATCH (s)-[:RESOLVES_TO]->(target:Concept)
RETURN s.id AS sourceId, s.title AS sourceTitle, s.resource AS resource,
       s.author AS author, target.conceptId AS targetConceptId
LIMIT 25
```

### Follow a Replacement

```cypher
MATCH (old:Concept {conceptKey: $conceptKey})-[:SUPERSEDED_BY]->(replacement:Concept)
RETURN replacement.conceptId AS conceptId, replacement.title AS title
LIMIT 25
```

### Find Attested Computations

Pass `$type` as `Attested Computation`.

```cypher
MATCH (c:Concept {type: $type})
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

Normalize the `runtime` field onto `:Concept` and represent declared
parameters as `:Parameter` nodes when they need graph queries. Preserve the
original frontmatter as well. This graph importer only indexes references; it
does not run the referenced computation, executor, or attester.

## Go Ingestion Boundary

Keep parsing separate from persistence:

1. Scan only below the bundle root. Ignore dot-prefixed paths, reserved
   `index.md`/`log.md` files, and Markdown files without a non-empty `type`.
2. Parse YAML frontmatter and Markdown while retaining original source text
   and unknown extension fields. Reject or diagnose duplicate YAML keys.
3. Resolve links and path fields in a second pass after discovering all
   concepts. Resolve relative paths from the containing file and leading `/`
   paths from the bundle root. Do not follow symlinks outside the root or read
   external URIs.
4. Normalize accepted RFC 3339 date/date-time values to UTC `DATETIME`;
   preserve malformed source values for diagnostics rather than treating them
   as valid.
5. Derive lifecycle and trust signals from source data. Keep all valid
   verification events; do not add `verified` events that are not in the file.
6. Persist with parameterized Cypher and constrained keys. Update a concept
   and its importer-owned relationships atomically so removed links or
   provenance records do not remain stale.

The current example in [`main.go`](../main.go) implements the initial
Bundle/Concept slice of this model for `testdata/bundles/sample`: it upserts
Bundle and Concept nodes, `CONTAINS` relationships, and resolvable local
Markdown `LINKS_TO` relationships. It stores parsed frontmatter as YAML and the
parsed body, but does not yet retain byte-for-byte source Markdown or implement
provenance, verification, parameter, path-field, and asset relationships.
Constraints, timestamp normalization, and atomic stale-relationship cleanup
also remain future work; the current code should be treated as an example,
not a complete importer.
