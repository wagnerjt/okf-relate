<h1 align="center">OKF-Relate</h1>

<p align="center">
  <b>Turn OKF-compliant bundles into RelateDB compatible knowledge graphs for Humans and AI agents.</b>
</p>

<p align="center">
  <a href="https://github.com/wagnerjt/okf-relate/releases"><img src="https://img.shields.io/github/v/release/wagnerjt/okf-relate" alt="Release" /></a>
  <a href="https://github.com/open-knowledge-format/open-knowledge-format/commits/main/SPEC.md"><img src="https://img.shields.io/badge/OKF%20Spec-v0.3-green.svg" alt="OKF Spec v0.3" /></a>
  <a href="https://ghcr.io/wagnerjt/okf-relate"><img src="https://img.shields.io/badge/container-ghcr.io-blue.svg" alt="Container" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-Apache%202.0-blue.svg" alt="License" /></a>
</p>

![mcp-app](docs/assets/mcp-app.png)

**okf-relate** is a cli command that turns an [Open Knowledge Format (OKF)](https://github.com/open-knowledge-format/open-knowledge-format/) knowledge bundle into an in-memory RelateDB graph that agents and developers can explore through MCP or package as a single `.rl` database file. It comes packaged as a docker container and can serve your knowledge or explore as a MCP App.

It does not generate an answer or call an LLM itself. MCP clients use the
graph-backed resources and tools to retrieve bundle concepts, follow links,
and assemble bounded context for their own workflows.

## The problem this solves

Engineering knowledge is often spread across specifications, architecture
decisions, design notes, and operational documentation. Markdown is easy to
author and review, but its concepts and cross-references are difficult for
tools to traverse consistently. OKF-Relate reads those bundles, represents
their concepts and local links as graph nodes and relationships, and makes
that connected context available through graph-backed search and MCP tools.

The project is a practical example of using Relate's embedded graph engine
for an agent-facing knowledge workflow: it imports concepts into Relate,
preserves links between them, and supports both an in-memory MCP service and
a durable graph export. It does not generate an LLM answer; agents can use
the graph context and MCP tools in their own workflow.

Refer to the [additional use cases](docs/relate.md#the-problem-and-this-projects-approach)

## Getting started

- [How it works and usage examples](docs/how.md) - Choose an included bundle, run it over MCP, or export it to a persistent RelateDB (`.rl`) graph.
- [Graph Specification](docs/graph-spec.md) - The graph schema for the OKF bundle and example queries.
  - Each cypher query is defined in its [own Attested Computation](docs/computations/graph/index.md)
- Capabilities
  - [Export Command](docs/export.md) - Export an OKF bundle to a persistent RelateDB graph.
  - [MCP Command](docs/mcp.md) - MCP resources, tools, graph model.
  - [MCP App](docs/mcp.md#mcp-app-graph-explorer) - The MCP App for workflows and deeper insights into the OKF bundle
- [Dev Playbook](docs/playbook/dev.md) - Playbooks for the development environment and setup.
- [Hackathon and Relate context](docs/relate.md) - The project use case and the Relate product fit.

| Workflow    | Use it when                                                                                                                                             |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Export**  | Another RelateDB process or client needs a durable `.rl` graph.                                                                                         |
| **MCP**     | An agent needs live access to concepts and graph-assembled context. MCP builds a temporary in-memory graph and is not backed by an exported `.rl` file. |
| **MCP App** | A user wants to explore concepts, links, facets, and attested computations visually.                                                                    |

## Experiment

The quickest way to get started is with the Docker image. These examples use
the `docs/` directory for simplicity.

```bash
docker pull ghcr.io/wagnerjt/okf-relate:latest
docker run --rm ghcr.io/wagnerjt/okf-relate:latest version
```

### Serve the OKF bundle via MCP

Clone the repository, enter the checkout, and start the MCP server. The Docker
image contains the CLI, but the bundle files are mounted into the container
from the checkout:

```bash
git clone https://github.com/wagnerjt/okf-relate.git
cd okf-relate
docker run --rm \
  --publish 8080:8080 \
  --mount "type=bind,source=$PWD,target=/workspace,readonly" \
  --workdir /workspace \
  ghcr.io/wagnerjt/okf-relate:latest \
  mcp --bundle docs --port 8080
```

The MCP server is available at `http://127.0.0.1:8080/mcp`. HTTP is the
default transport for the `mcp` command. Check that it is ready:

```bash
curl http://127.0.0.1:8080/ready
```

#### Connect your agent

```json
{
  "servers": {
    "okf-relate-server": {
      "type": "http",
      "url": "http://127.0.0.1:8080/mcp"
    }
  }
}
```

And ask your agent (assuming you are serving the docs)

```prompt
What is the purpose of okf-relate and the problem it solves?
```

A successful result should identify the relevant OKF bundle concepts and
summarize or cite their source context, rather than merely restate this README.

```prompt
What schema does the okf-relate use when creating OKF knowledge bundles within relatedb?
```

### Export the OKF bundle as a RelateDB `.rl` file

Use a stable `--bundle-id` when rebuilding the same bundle so nodes retain a
consistent identity:

```bash
docker run --rm \
  --mount "type=bind,source=$PWD,target=/workspace" \
  --workdir /workspace \
  ghcr.io/wagnerjt/okf-relate:latest export relate \
  --bundle docs/ \
  --bundle-id okf-relate-docs \
  --output graph/my_graph.rl
```

This mounts the checkout into the container so the CLI can read `docs/` and
write the graph under `graph/`. You can then use Relate tools such as
`relate push` to push the subgraph identified by `okf-relate-docs` into a
Neo4j graph.

## Bundles to explore

The same commands work with these included bundles:

| Bundle                                                                               | What it contains                                                                                                                                                                                                                                                                                                   | Use Case                      | Graph Stats                 | RelateDB Exported Location |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------- | --------------------------- | --- | 
| [`testdata/bundles/sample/`](testdata/bundles/sample/index.md)                       | A compact sample merchandise-store catalog.                                                                                                                                                                                                                                                                        | Simple Wiki-as-a-file         | 5 nodes, 11 relationships   | [Graph](./graph/sample-bundle.rl)
| [`docs/`](docs/index.md)                                                             | This project's `okf-relate` documentation, guides, and references defined as an OKF bundle.                                                                                                                                                                                                                        | Product Documentation Serving | 24 nodes, 84 relationships | [Graph](./graph/okf-relate-docs.rl)  |
| [`testdata/bundles/relatedb-okf-docs/`](testdata/bundles/relatedb-okf-docs/index.md) | Relate's v1.5.0 documentation corpus, useful for exploring a software-factory knowledge graph of specifications, ADRs, and engineering design and review/planning material. It was pulled from the [official Relate v1.5.0 source](https://github.com/relatedb/relate/tree/v1.5.0) and converted to an OKF bundle. | Software Factory              | 868 nodes, 4k relationships | [Graph](./graph/relatedb-software.rl) |

### The docker compose commands

It might be easier to run via docker compose for mcp serving

```yaml
services:
  relate-example:
    image: ghcr.io/wagnerjt/okf-relate:latest
    working_dir: /workspace
    volumes:
      - .:/workspace:ro
    ports:
      - "8080:8080"
    command:
      - mcp
      - --bundle
      - docs/
      - --port
      - "8080"
```

```sh
docker compose up -d
```

## MCP App Graph Explorer

Connect your agent harness of choice and check out the MCP App. You just need to guide your agent to explore the MCP App or to search for concepts and have a compatible harness that supports MCP Apps.

The server advertises the `io.modelcontextprotocol/ui` extension. Only
`list_concepts` and `search_concepts` link to `ui://okf/explorer`, so those
tools can open the app without opening another app for every `get_concept`,
`assemble_context`, or `ask_knowledge_base` call.

### Graph View

![mcp-app](docs/assets/mcp-app.png)

The explorer loads `okf://graph.json` for the full graph and facets, then uses
the existing `get_concept` tool and `okf://concept/{+id}` resource for concept
details and raw Markdown. The graph JSON is assembled from RelateDB's
`:Bundle`/`:Concept` nodes and `CONTAINS`/`LINKS_TO` relationships; it does not
reconstruct graph links from the source bundle. Search/list tool results are
also consumed by the app to focus or filter the explorer. `get_concept` is
available to the app but has no UI resource link, so its calls do not trigger
another app render.

### Filter view

![mcp-app](docs/assets/filter-view.png)

The app-only `run_attested_computation` tool can execute a selected embedded
computation (cypher queries) for the okf bundle from this explorer; In this case, it uses the defined computations in the bundle given the `bundleId` is supplied by the server, while
the computation's other required parameters must be provided by the caller.

### Attested Computation Definition

![mcp-app](docs/assets/attested-computation-definition.png)

Viewing General Attested Computation definitions are supported for your own bundle usage.

### Live Schema

![mcp-app](docs/assets/live-schema.png)

The explorer's Help dialog separates the live, Neo4j-style schema summary,
canonical graph specification, and embedded computation references into
distinct sections. The live summary reflects the currently implemented graph
model as well as the number of concepts and relationships that can be easily found.

## Hackathon fit

OKF-Relate began as a Relate by Neo4j Hackathon project. It uses the Relate Go
client and embedded graph engine to connect bundle concepts and their local
Markdown links, then exposes that graph through MCP or persistent export.
See [Hackathon and Relate context](docs/relate.md) for the original motivation
and more product context.

## Acknowledgments

Thank you to [Abdul Salam (`abcubed3`)](https://github.com/abcubed3) for
creating [OKF-Go](https://github.com/abcubed3/okf/) and for the substantial
work and tooling he has contributed to the OKF ecosystem. This project builds
on the SDK's bundle models and parser. RelateDB and Cypher provide this
project's graph storage and query layer; for bounded context assembly, it
still uses OKF-Go's BFS assembler on graph data read from Relate. See the
[OKF-Go integration concept](docs/okf-go.md) for details.
