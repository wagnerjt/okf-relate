---
type: Guide
title: How OKF-Relate works
description: "How OKF bundles are parsed into RelateDB graphs, served through MCP, and exported to persistent graph files."
tags: ["guide", "usage", "mcp", "export", "relatedb"]
status: draft
---

# How OKF-Relate works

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

## Run the MCP server

From the repository root, start the HTTP MCP server with a bundle directory:

```sh
go run ./cmd/okf-relate/main.go mcp \
  --bundle testdata/bundles/sample \
  --port 8080
```

The server defaults to port `8080`; the example endpoint is
`http://127.0.0.1:8080/mcp`. Keep the command running while the MCP client is
connected. The MCP server parses the bundle and constructs its own in-memory
RelateDB graph; it does not open a graph file produced by `export`.

For the resource URIs, tool inputs, graph queries, reload behavior, and
VS Code connection details, see the [MCP server capability](mcp.md).

## Export a persistent graph

To create a RelateDB `.rl` file, run:

```sh
go run ./cmd/okf-relate/main.go export relate \
  --bundle testdata/bundles/sample \
  --bundle-id sample \
  --output graph/sample.rl
```

Use a stable `--bundle-id` when updating the same bundle. The command creates
the output directory when needed and upserts the bundle and concept nodes.
The `relate` export type also accepts the alias `relatedb`.

The resulting file is persistent and can be opened by the RelateDB CLI, for
example:

```sh
relate serve --database ./graph/sample.rl --bolt 7687 --read-only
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
