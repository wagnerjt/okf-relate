# Graph query computations

These draft contracts express the query examples in the
[graph model specification](/graph-spec.md) as OKF Attested Computations.
Every query is scoped to a bundle with `$bundleId`. They remain drafts until
the graph model, Relate query compatibility, executor, and receipt attester
are implemented and tested.

## Bundle and concept filters

- [List concepts in a bundle](/computations/graph/list-concepts-in-bundle.md)
- [Filter concepts by type](/computations/graph/filter-by-type.md)
- [Filter concepts by tag](/computations/graph/filter-by-tag.md)
- [Filter concepts by status](/computations/graph/filter-by-status.md)
- [Filter fresh concepts](/computations/graph/filter-fresh-concepts.md)
- [Filter stale concepts](/computations/graph/filter-stale-concepts.md)
- [Combine concept filters](/computations/graph/combine-concept-filters.md)

## Trust and relationships

- [Find human-reviewed concepts](/computations/graph/human-reviewed-concepts.md)
- [Find machine-confirmed concepts](/computations/graph/machine-confirmed-concepts.md)
- [Find unverified concepts](/computations/graph/unverified-concepts.md)
- [Find outbound links](/computations/graph/outbound-links.md)
- [Find inbound links](/computations/graph/inbound-links.md)
- [Inspect provenance](/computations/graph/inspect-provenance.md)
- [Follow a replacement](/computations/graph/follow-replacement.md)
- [Find Attested Computations](/computations/graph/find-attested-computations.md)

## Shared execution and attestation

- [Relate Cypher executor contract](/references/executors/relate-cypher.md)
- [Read-query receipt attester contract](/references/attesters/relate-query-receipt.md)
