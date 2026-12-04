---
type: Capability
title: Export an OKF bundle to RelateDB
description: "Use the okf-relate CLI to persist an OKF bundle as a RelateDB graph file."
tags: ["cli", "export", "relatedb", "okf", "capability"]
status: draft
generated:
  by: "agent/okf-skill"
  at: "2026-12-02T12:00:00Z"

verified:
  - by: "human:wagnerjt"
    at: "2026-12-02T12:20:00Z"
---

# Export an OKF bundle to RelateDB

The `okf-relate export` command parses an OKF bundle and writes its graph to a
persistent RelateDB `.rl` file. It supports `relate` and `relatedb` as
aliases for the RelateDB export type.

From the repository root:

```sh
go run export relate \
  --bundle docs \
  --bundle-id okf-relate-docs \
  --output graph/okf-relate-docs.rl
```

The command resolves and parses the bundle, opens the destination with the
Relate Go client, and upserts the bundle and concept nodes. It stores bundle
metadata and concept properties, including frontmatter, body, citations,
resolved query, and full-text search text. It creates `CONTAINS` relationships
from the bundle to concepts and directed `LINKS_TO {fragment}` relationships
for resolvable local Markdown links and attested-computation paths declared by
`computation`, `executor.resource`, `attester.resource`, and `sources[].resource`.
A `concept_search` full-text index is created for graph search.

The exporter merges nodes by bundle/concept identity and updates their
properties. It does not remove old relationships when source links are
deleted; use a fresh output file when you need a clean rebuild.

Export creates a persistent graph; it does not start an MCP server. To serve
a bundle through MCP, use the [MCP server capability](mcp.md). For an overview
of both workflows, see the [usage guide](how.md).

_Note:_ For an upstream-sized software-factory corpus, use
`testdata/bundles/relatedb-okf-docs` as the bundle as the bundle ID. See the [usage guide](how.md) for all included bundle options.

## Options

| Flag          | Default          | Description                                                                               |
| ------------- | ---------------- | ----------------------------------------------------------------------------------------- |
| `--bundle`    | `.`              | Path to the OKF bundle directory.                                                         |
| `--bundle-id` | A generated UUID | Stable identity used to scope this bundle's graph nodes.                                  |
| `--output`    | `graph.rl`       | Destination path for the RelateDB graph file. Parent directories are created when needed. |
