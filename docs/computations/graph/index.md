# Graph query computations

These draft contracts express the query examples in the
[graph model specification](/graph-spec.md) as OKF Attested Computations.
Every query is scoped to a bundle with `$bundleId`. They remain drafts until
the graph model, Relate query compatibility, executor, and receipt attester
are implemented and tested.

## Bundle and concept filters

- [List concepts in a bundle](./list-concepts-in-bundle.md)
- [Filter concepts by type](./filter-by-type.md)
- [Filter concepts by tag](./filter-by-tag.md)
- [Filter concepts by status](./filter-by-status.md)
- [Filter fresh concepts](./filter-fresh-concepts.md)
- [Filter stale concepts](./filter-stale-concepts.md)
- [Combine concept filters](./combine-concept-filters.md)

## Trust and relationships

- [Find human-reviewed concepts](./human-reviewed-concepts.md)
- [Find machine-confirmed concepts](./machine-confirmed-concepts.md)
- [Find unverified concepts](./unverified-concepts.md)
- [Find outbound links](./outbound-links.md)
- [Find inbound links](./inbound-links.md)
- [Inspect provenance](./inspect-provenance.md)
- [Follow a replacement](./follow-replacement.md)
- [Find Attested Computations](./find-attested-computations.md)

## Shared execution and attestation

- [Relate Cypher executor contract](/references/executors/relate-cypher.md)
- [Read-query receipt attester contract](/references/attesters/relate-query-receipt.md)
