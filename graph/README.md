# Exported graphs from the bundle

This directory contains the bundles internally to this repository their description and how they were exported via the `okf-relate` cli.

## Bundles to explore

The same commands work with these included bundles:

| Bundle                                                                               | What it contains                                                                                                                                                                                                                                                                                                   | Use Case                      | Graph Stats                 | RelateDB Exported Location |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------- | --------------------------- | --- | 
| [`testdata/bundles/sample/`](testdata/bundles/sample/index.md)                       | A compact sample merchandise-store catalog.                                                                                                                                                                                                                                                                        | Simple Wiki-as-a-file         | 5 nodes, 11 relationships   | [Graph](./sample-bundle.rl)
| [`docs/`](docs/index.md)                                                             | This project's `okf-relate` documentation, guides, and references defined as an OKF bundle.                                                                                                                                                                                                                        | Product Documentation Serving | 24 nodes, 84 relationships | [Graph](./okf-relate-docs.rl)  |
| [`testdata/bundles/relatedb-okf-docs/`](testdata/bundles/relatedb-okf-docs/index.md) | Relate's v1.5.0 documentation corpus, useful for exploring a software-factory knowledge graph of specifications, ADRs, and engineering design and review/planning material. It was pulled from the [official Relate v1.5.0 source](https://github.com/relatedb/relate/tree/v1.5.0) and converted to an OKF bundle. | Software Factory              | 868 nodes, 4k relationships | [Graph](./relatedb-software.rl) |

## Commands for Export

Below you will find the commands used the generate each realtedb graph.

### Sample OKF Bundle

```sh
$ go run cmd/okf-relate/main.go export relate --bundle testdata/bundles/sample/ --bundle-id sample --output graph/sample-bundle.rl
# Loaded 5 concepts from /workspaces/relate/testdata/bundles/sample into /workspaces/relate/graph/sample-bundle.rl
# Successfully exported OKF bundle to RelateDB (.rl) at /workspaces/relate/graph/sample-bundle.rl! 🎉
```

### OKF-Relate Product Documentation bundle

```sh
$ go run cmd/okf-relate/main.go export relate --bundle docs/ --bundle-id okf-relate --output graph/okf-relate-docs.rl
# Loaded 24 concepts from /workspaces/relate/docs into /workspaces/relate/graph/okf-relate-docs.rl
# Successfully exported OKF bundle to RelateDB (.rl) at /workspaces/relate/graph/okf-relate-docs.rl!
```

### RelateDB Software Factory bundle

```sh
$ go run cmd/okf-relate/main.go export relate --bundle testdata/bundles/relatedb-okf-docs/ --bundle-id relatedb-software --output graph/relatedb-software.rl
# Loaded 868 concepts from /workspaces/relate/testdata/bundles/relatedb-okf-docs into /workspaces/relate/graph/relatedb-software.rl
# Successfully exported OKF bundle to RelateDB (.rl) at /workspaces/relate/graph/relatedb-software.rl! 
```