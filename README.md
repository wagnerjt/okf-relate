# OKF Relate

OKF-Relate is a cli command that turns an [Open Knowledge Format (OKF)](https://github.com/open-knowledge-format/open-knowledge-format/) knowledge bundle into a
RelateDB graph that agents and developers can explore through MCP or persist
as a `.rl` database file.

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

Refer to the [current usecases](https://github.com/open-knowledge-format/open-knowledge-format/tree/main/usecases/) -- (as of 12/03/2026 there are none added to the repo) and the community [proposed open ideas](https://github.com/open-knowledge-format/open-knowledge-format/pulls?q=is%3Apr+state%3Aopen+usecase) for usecases for OKF.

## Getting started

- [How it works and usage examples](docs/how.md) - Choose an included bundle, run it over MCP, or export it to a persistent RelateDB (.rl) graph.
- [Graph Specification](docs/graph-spec.md) - The graph schema for the OKF and example queries.
- Capabilities
  - [Export Command](docs/export.md) - Export an OKF bundle to a persistent RelateDB graph.
  - [MCP Command](docs/mcp.md) - MCP resources, tools, graph model, and backing queries.
- [Dev Playbook](./dev.md) - Playbooks for Development environment and setup
- [Hackathon and Relate context](docs/relate.md) - Official rules, the project use case, and the Relate product fit.

## Bundles to explore

The same commands work with these included bundles:

| Bundle                                                                               | What it contains                                                                                                                                                                                                                                                                                                   | Use Case                      |
| ------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------- |
| [`testdata/bundles/sample/`](testdata/bundles/sample/index.md)                       | A compact sample merchandise-store catalog.                                                                                                                                                                                                                                                                        | Simple Wiki-as-a-file         |
| [`docs/`](docs/index.md)                                                             | This project's OKF documentation bundle.                                                                                                                                                                                                                                                                           | Product Documentation Serving |
| [`testdata/bundles/relatedb-okf-docs/`](testdata/bundles/relatedb-okf-docs/index.md) | Relate's v1.5.0 documentation corpus, useful for exploring a software-factory knowledge graph of specifications, ADRs, and engineering design and review/planning material. It was pulled from the [official Relate v1.5.0 source](https://github.com/relatedb/relate/tree/v1.5.0) and converted to an OKF bundle. | Software Factory              |

## Experiment

The quickest way to get started is with the Docker image. These examples use
the `docs/` directory for simplicity.

```bash
docker pull ghcr.io/wagnerjt/okf-relate:latest
docker run --rm ghcr.io/wagnerjt/okf-relate:latest version
```

### Export the OKF bundle as a RelateDB `.rl` file

Run this from the directory where you want the `okf-relate` checkout created; the command mounts that cloned directory into the container.

```bash
git clone https://github.com/wagnerjt/okf-relate.git
cd okf-relate
docker run --rm \
  --mount "type=bind,source=$PWD/okf-relate,target=/workspace" \
  --workdir /workspace \
  ghcr.io/wagnerjt/okf-relate:latest export relate \
  --bundle docs/ \
  --bundle-id okf-relate-docs \
  --output graph/my_graph.rl
```

> This mounts the cloned checkout into the container so the CLI can read
> `docs/` and write the resulting graph under `graph/`. You can then use Relate
> tools such as `relate push` to push the subgraph identified by
> `okf-relate-docs` into a Neo4j graph.

### Serve the OKF bundle via MCP

```bash
docker run --rm --publish 8080:8080 \
  --mount "type=bind,source=$PWD/okf-relate,target=/workspace,readonly" \
  --workdir /workspace \
  ghcr.io/wagnerjt/okf-relate:latest \
  mcp --bundle docs/ --port 8080
```

Use `docs` or `testdata/bundles/sample` as the `--bundle` value to try the
other included examples.
From the repository root, the equivalent Docker Compose commands are:

```bash
# Export the docs bundle once.
docker compose --profile export run --build --rm export-docs

# Serve the docs bundle over MCP.
docker compose up --build relate-example
```

The MCP server is available at `http://127.0.0.1:8080/mcp`.

> _Note_: The image contains the CLI, not the sample bundle files. To serve a
> bundle, mount the checkout and publish the HTTP port. HTTP is the default
> transport for the `mcp` command:

## Hackathon fit

The [official rules](https://relate.devpost.com/rules) call for an original
project that uses Relate, with setup instructions and a demo. This project
uses the Relate Go client and embedded graph to connect bundle concepts and
their local Markdown links, then exposes that graph through MCP or a
persistent export. Refer to the [hackathon doc](./docs/relate.md) for more context.

## Acknowledgments

Thank you to [Abdul Salam (`abcubed3`)](https://github.com/abcubed3) for
creating [OKF-Go](https://github.com/abcubed3/okf/) and for the substantial
work and tooling he has contributed to the OKF ecosystem. This project builds
on the SDK's bundle models and parser. RelateDB and Cypher provide this
project's graph storage and query layer; for bounded context assembly, it
still uses OKF-Go's BFS assembler on graph data read from Relate. See the
[OKF-Go integration concept](docs/okf-go.md) for details.
