---
type: Capability
title: OKF-Relate MCP server
description: "Serves an OKF bundle as MCP resources and graph-backed tools using an in-memory RelateDB graph."
tags: ["mcp", "relatedb", "okf", "capability"]
status: stable
generated:
  by: "agent/okf-skill"
  at: "2026-12-02T12:00:00Z"

verified:
  - by: "human:wagnerjt"
    at: "2026-12-02T12:20:00Z"
---

# OKF-Relate MCP server

The `okf-relate mcp` command parses an OKF bundle, imports it into an
in-memory RelateDB graph, and exposes the graph through the Model Context
Protocol (MCP) over Streamable HTTP. The MCP server does not read an exported
`.rl` file at this time; it builds its own temporary graph from the bundle directory.

Run it from the repository root after `make deps` has installed the Relate FFI library and Go dependencies:

```sh
go run mcp \
  --bundle docs \
  --port 8080
```

Keep the process running while the MCP client is connected over streamable http. A MCP client can use `http://127.0.0.1:8080/mcp` to connect or with your harness, for example in VS Code's editor-managed MCP configuration, the server entry has this shape:

```json
{
  "servers": {
    "okf-server": {
      "type": "http",
      "url": "http://127.0.0.1:8080/mcp"
    }
  }
}
```

You can then begin chatting with your agent about the content within your Knowledge bundle. All OKF bundles are now a fully functioning knowledge base over markdown. You can refer to the resources and tools exposed in [MCP resources](#mcp-resources) to allow searching and content finding easier.

_Extra:_ To serve another included corpus, replace `--bundle docs` with
`testdata/bundles/sample` or `testdata/bundles/relatedb-okf-docs`. The latter
is a software-factory example pulled from the [official Relate v1.5.0 source](https://github.com/relatedb/relate/tree/v1.5.0); see the [usage guide](how.md) for bundle details. The MCP server also exposes the `GET /health` returns `200 OK` while the HTTP server is running and `GET /ready` returns `503 Service Unavailable` when no graph is loaded and `200 OK` after the bundle has been parsed and imported. Initial loading currently completes before the HTTP listener starts, so probes during startup receive a connection error until the listener is available. The server logs the initial parse-and-load duration to stderr before it starts listening.

## Graph construction and lifecycle

At startup the OKF parser reads the bundle directory. The importer creates a
`:Bundle` node with bundle metadata and a `:Concept` node for each valid
concept. Concept keys are scoped by the fixed MCP bundle ID. The importer
stores frontmatter, body text, type, title, description, tags, lifecycle
status, trust tier, citations, resolved computation query, and full-text
search text.

Each concept is connected to its bundle with `CONTAINS`. Resolvable local
Markdown links and attested-computation paths declared by `computation`,
`executor.resource`, `attester.resource`, and `sources[].resource` become
directed `LINKS_TO` relationships; link fragments are retained as a
relationship property. The importer also creates a full-text index named
`concept_search` over each concept's `searchText`, assembled from its ID, title,
description, tags, and body.

The file watcher monitors Markdown files below the bundle directory. On a
create, write, or remove event it reparses the bundle and builds a replacement
in-memory graph. The server swaps to the replacement under a lock and closes
the old database after active requests finish.

### Data flow

```mermaid
flowchart LR
    bundle["OKF bundle directory"] --> parser["Parser"]
    parser --> db["In-memory RelateDB"]

    db -.->|relationship| contains["CONTAINS"]
    db -.->|relationship| links["LINKS_TO"]
    db -.->|full-text index| search["concept_search"]

    subgraph mcp["MCP server"]
        resources["MCP resources"]
        tools["MCP tools"]
        cypher["Cypher queries"]
        traversal["Context traversal"]
        app["MCP App explorer"]

        tools -.->|executes| cypher
        tools --> traversal
        resources --> app
        tools --> app
    end

    db --> resources
    db --> tools
```

For a persistent `.rl` graph that can be used separately from the MCP
process, use the [export CLI capability](export.md). See the [usage guide](how.md) for the distinction between serving a bundle and exporting it.

## MCP resources

- `okf://index` builds a Markdown bundle index from the `:Bundle` properties
  and its contained concepts.
- `okf://concept/{+id}` returns the stored concept as Markdown frontmatter
  followed by its body.
- `okf://graph.json` returns bundle metadata, concept nodes, `LINKS_TO` edges,
  and type/tag facets from RelateDB.
- `okf://schema.json` returns the live `Bundle` and `Concept` labels and
  `CONTAINS`/`LINKS_TO` relationship counts for the loaded graph.
- `okf://graph-spec` serves the canonical `docs/graph-spec.md` document as
  Markdown, independent of which OKF bundle is loaded.
- `okf://computations` serves the embedded graph computations and their
  execution and attestation references as Markdown.
- `ui://okf/explorer` serves the interactive MCP App graph explorer.

The Markdown and graph resources query the in-memory Relate graph for each
read. A missing bundle or concept, a failed connection, or a query/decode error
is returned to the MCP client.

## MCP tools

All tools read from the Relate graph. `list_concepts` and `search_concepts`
return summaries containing concept IDs, type, title, description, tags,
status, trust tier, and replacement ID where present.
`run_attested_computation` is available only to the MCP App. It selects from
the embedded computation catalog and executes only its predefined read query;
it never accepts Cypher text from the caller.

| Tool                         | Inputs                                            | Behavior                                                                                                                                                                                                                                                |
| ---------------------------- | ------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `list_concepts`              | `exclude_deprecated`                              | Lists contained concepts in ID order; optionally omits deprecated concepts.                                                                                                                                                                             |
| `search_concepts`            | `query`, `type`, `tag`, `exclude_deprecated`      | Fetches the bundle's concepts, then applies case-insensitive type/tag filters and an all-query-token substring match over ID, title, description, body, and tags.                                                                                       |
| `get_concept`                | `id`                                              | Returns the concept's frontmatter and body, plus stored trust tier, resolved query, and citations.                                                                                                                                                      |
| `assemble_context`           | `id`, `depth`, `direction`, `max_chars`, `format` | Queries concepts and links, builds an assembly graph, then traverses it from the requested ID to produce bounded XML or Markdown context.                                                                                                               |
| `ask_knowledge_base`         | `query`, optional `seed_concept`, `depth`         | Uses Relate full-text search to rank up to ten matching IDs, selects the top match unless a seed is supplied, and returns those IDs with graph-assembled context. It does not generate an LLM answer.                                                   |
| `list_attested_computations` | optional `name`                                   | MCP-App-only. Returns the embedded computation payloads (including declared parameters and fixed Cypher), optionally filtered by ID, filename, or title.                                                                                                |
| `run_attested_computation`   | `name`, optional `parameters`                     | MCP-App-only. Matches an embedded computation by exact ID or title, validates declared parameter names/types and required values, binds `bundleId` to the loaded bundle, preflights with `EXPLAIN`, and returns query, parameters, rows, and a receipt. |

## MCP App Graph Explorer

The server advertises the `io.modelcontextprotocol/ui` extension. Only
`list_concepts` and `search_concepts` link to `ui://okf/explorer`, so those
tools can open the app without opening another app for every `get_concept`,
`assemble_context`, or `ask_knowledge_base` call.

### Graph View

![mcp-app](./assets/mcp-app.png)

The explorer loads `okf://graph.json` for the full graph and facets, then uses
the existing `get_concept` tool and `okf://concept/{+id}` resource for concept
details and raw Markdown. The graph JSON is assembled from RelateDB's
`:Bundle`/`:Concept` nodes and `CONTAINS`/`LINKS_TO` relationships; it does not
reconstruct graph links from the source bundle. Search/list tool results are
also consumed by the app to focus or filter the explorer. `get_concept` is
available to the app but has no UI resource link, so its calls do not trigger
another app render.

### Filter view

![mcp-app](./assets/filter-view.png)

The app-only `run_attested_computation` tool can execute a selected embedded
computation (cypher queries) for the okf bundle from this explorer; In this case, it uses the defined computations in the bundle given the `bundleId` is supplied by the server, while
the computation's other required parameters must be provided by the caller.

### Attested Computation Definition

![mcp-app](./assets/attested-computation-definition.png)

Viewing General Attested Computation definitions are supported for your own bundle usage.

### Live Schema

![mcp-app](./assets/live-schema.png)

The explorer's Help dialog separates the live, Neo4j-style schema summary,
canonical graph specification, and embedded computation references into
distinct sections. The live summary reflects the currently implemented graph
model as well as the number of concepts and relationships that can be easily found.

### MCP App Tools in Cypher

`list_concepts`, `search_concepts`, and `get_concept` query the
`(:Bundle)-[:CONTAINS]->(:Concept)` model. The main list query is:

```cypher
MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept)
RETURN c.conceptId, c.path, c.type, c.title, c.description, c.tags,
       c.status, c.trustTier, c.supersededBy, c.frontmatterYaml,
       c.bodyMarkdown, c.citationsJson, c.resolvedQuery
ORDER BY c.conceptId
```

`get_concept` adds a `WHERE c.conceptId = $conceptId` filter. The regular
`search_concepts` tool currently applies its text and optional filters in Go
after querying these stored concept properties.

`assemble_context` and the context phase of `ask_knowledge_base` load
`CONTAINS` concepts and their `LINKS_TO` neighbors with:

```cypher
MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(source:Concept)
OPTIONAL MATCH (source)-[:LINKS_TO]->(target:Concept)
RETURN source.conceptId, collect(DISTINCT target.conceptId)
ORDER BY source.conceptId
```

The full-text index uses this schema:

```cypher
CREATE FULLTEXT INDEX concept_search IF NOT EXISTS
FOR (c:Concept) ON EACH [c.searchText]
```

For `ask_knowledge_base`, query terms are lowercased, tokenized, deduplicated,
and common stop words are removed. A Relate `SEARCH` is run for each term.
Matches are ranked by summed inverse-document-frequency weights, with the
full-text BM25 score as a tie-breaker. The result includes up to ten matching
concept IDs. Unless `seed_concept` is given, the highest-ranked match starts
the graph traversal. The matched-ID list and assembled context share a
16,000-character budget.

### Acknowledgement

The embedded explorer UI is adapted from [OKF-Go's MCP Apps implementation](https://github.com/abcubed3/okf/commit/491944d6faced22c6f2954a83a1d15c330b4f7da) and distributed under Apache-2.0, matching the upstream license. Additional [acknowledgements here](/okf-go.md).
