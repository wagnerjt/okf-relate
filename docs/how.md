---
type: Guide
title: How OKF-Relate works
description: "How OKF bundles are parsed into RelateDB graphs, served through MCP, and exported to persistent graph files."
tags: ["guide", "usage", "mcp", "export", "relatedb"]
status: stable
---

# How OKF-Relate works

This guide is part of the [OKF-Relate documentation bundle](index.md). It
covers the main ways to try the project with its included bundles, serve
concepts over MCP, and export a persistent graph.

OKF-Relate reads an OKF bundle, parses its concepts and links, then stores
them as a RelateDB graph. The same graph model powers two workflows:

1. **Serve the source bundle over MCP.** The server creates a temporary
   in-memory graph and exposes resources and graph-backed tools.
2. **Export a persistent graph.** The CLI writes a `.rl` database file that
   can be opened separately with RelateDB tools.

The graph has a `:Bundle` node, `:Concept` nodes, `CONTAINS` relationships
from the bundle, and `LINKS_TO` relationships for resolvable local Markdown
links. Concept properties preserve the parsed frontmatter and Markdown body,
along with searchable text and selected derived metadata.

Refer to the [graph specification](./graph-spec.md) for the shape and queries that can be executed.

## Choose a bundle

The MCP example below uses the repository's own `docs` bundle, while the
export example uses the larger upstream documentation corpus. In the
development container, `make deps` installs the Relate FFI library and Go
dependencies; `make run` supplies the linker paths for each command. Try
another included bundle by changing the `--bundle` path:

| Bundle                                                                               | What it contains                                                                                                                                                                                                                                                                                                   | Use Case                      | Graph Stats                 |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------- | --------------------------- |
| [`testdata/bundles/sample/`](testdata/bundles/sample/index.md)                       | A compact sample merchandise-store catalog.                                                                                                                                                                                                                                                                        | Simple Wiki-as-a-file         | 5 nodes, 11 relationships   |
| [`docs/`](docs/index.md)                                                             | This project's `okf-relate` documentation, guides, and references defined as an OKF bundle.                                                                                                                                                                                                                        | Product Documentation Serving | 24 nodes, 84 relationships  |
| [`testdata/bundles/relatedb-okf-docs/`](testdata/bundles/relatedb-okf-docs/index.md) | Relate's v1.5.0 documentation corpus, useful for exploring a software-factory knowledge graph of specifications, ADRs, and engineering design and review/planning material. It was pulled from the [official Relate v1.5.0 source](https://github.com/relatedb/relate/tree/v1.5.0) and converted to an OKF bundle. | Software Factory              | 868 nodes, 4k relationships |

## Run the MCP server

From the repository root, start the HTTP MCP server with the project docs:

```sh
go run mcp \
  --bundle docs \
  --port 8080
```

The server defaults to port `8080`; the example endpoint is
`http://127.0.0.1:8080/mcp`. Keep the command running while the MCP client is
connected. The MCP server parses the bundle and constructs its own in-memory
RelateDB graph; it does not open a graph file produced by `export`.

For the resource URIs, tool inputs, graph queries, reload behavior, and
VS Code connection details, see the [MCP server capability](mcp.md).
To explore another corpus, replace `docs` with
`testdata/bundles/sample` or `testdata/bundles/relatedb-okf-docs`.

## Export a persistent graph

To create a RelateDB `.rl` file, run:

```sh
go run export relate \
  --bundle testdata/bundles/relatedb-okf-docs \
  --bundle-id relatedb-v1.5.0 \
  --output graph/relatedb-v1.5.0.rl
```

Use a stable `--bundle-id` when updating the same bundle. The command creates
the output directory when needed and upserts the bundle and concept nodes.
The `relate` export type also accepts the alias `relatedb`.
Use `docs` or `testdata/bundles/sample` as the bundle path to export either
of the other included examples.

The resulting file is persistent and can be opened by the RelateDB CLI, for
example:

```sh
relate serve --database ./graph/relatedb-v1.5.0.rl --bolt 7687 --read-only
```

For flag defaults, graph contents, and merge behavior, see the
[export CLI capability](export.md). See [RelateDB](relate.md) for additional
CLI notes.

## Choosing a workflow

Use MCP when an agent needs live access to bundle concepts through
`list_concepts`, `search_concepts`, `get_concept`, `assemble_context`, or
`ask_knowledge_base`. The last tool uses Relate full-text search to select a
concept and returns matched IDs plus related graph context; it does not
generate an LLM answer.

Use `export relate` when another RelateDB process or client needs a durable
`.rl` graph. Both workflows use the same graph-building code, but the MCP
server's in-memory database and the exported file have separate lifecycles.
