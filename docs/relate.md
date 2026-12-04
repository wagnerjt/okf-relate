---
type: Info
title: Relate by Neo4j Hackathon
description: "The official hackathon requirements, how OKF-Relate uses the Relate graph engine, and the engineering knowledge problem it addresses."
tags: ["hackathon", "info"]
status: "stable"
generated:
  by: "agent/okf-skill"
  at: "2026-12-03T18:47:00Z"

verified:
  - by: "human:wagnerjt"
    at: "2026-12-02T12:20:00Z"
---

# Relate by Neo4j Hackathon

The [Relate by Neo4j Hackathon](https://relate.devpost.com/) was the inspiration for this repository.

## Inspiration

Engineering knowledge is often spread across specifications, architecture
decisions, design documents, and operational notes. Markdown makes those
materials easy to author, but their concepts and links can be hard for people
and AI agents to navigate consistently. By publishing all artifacts created by humans and agents into the Open Knowledge format, we can derive OKF-compatible tools like this to turn that knowledge into a connected graph. I was inspired by the Relate by Neo4j
Hackathon to replace the runtime of the in-memory graph from OKF-go to leverage the RelateDB for extended cypher query use instead of programmatic functions.

## What it does

**OKF-Relate** imports an [Open Knowledge Format (OKF) bundle](https://github.com/open-knowledge-format/open-knowledge-format/) into RelateDB,
representing concepts and their local links as graph nodes and relationships. This project uses the Relate Go sdk and embedded graph engine to store and
query this graph.

People and AI agents can find information and add context through the knowledge graph through various number of exposed MCP tools. People can leverage the MCP App for OKF-bundle inspection and analyzing their bundles. For example you can find all of the concepts that are related to another concept by some related depth traversal ignoring the concepts that have been deprecated. There are already pre-defined workflows that are ready to be executed live within the MCP app for easier exploration.

Additionally, if you want to ship your OKF bundle as a single file, **OKF-Relate** ships with an export feature to package your entire graph as a durable `.rl` database file attached to a `bundleId` to be used with the rest of the `relate` cli ecosystem. 

## How we built it

We built a Go CLI on top of OKF-Go's bundle parser and Relate's Go client and
embedded graph engine. The parser maps OKF-compliant bundles, by traversing the concepts, sources, and related links into a
RelateDB graph that can be queried with Cypher. The CLI exposes the graph
through MCP resources and tools, serves a browser-based graph explorer, and
can export a persistent `.rl` file.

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

## Challenges we ran into

The main challenges are the following:
1. Getting started with the go-sdk for relatedb as needing the CGO, the C headers and installation in a development environment. Solved with making the workspace as a `devcontainer`. Similarly faced with packaging and publishing reproducible docker images, also solved with the similar `Containerfile`. 
2. Connecting Markdown-first bundles to a useful graph without losing the identity of concepts or the meaning of their local links (defining the graph schema to be simple and flexible for increasing OKF Spec changes)
3. We also needed to support two distinct workflows: serving a temporary,
in-memory graph to MCP clients and exporting a durable graph for later use.
4. Keeping agent access grounded in retrievable concepts and source material,
rather than making the application itself generate answers, was another
important design constraint.

## Accomplishments that we're proud of

1. **OKF-Relate** is a consumer of the Open Knowledge Format specification, so its purpose extends to all use-cases you can think of related with working with this specification ([some are here](https://github.com/wagnerjt/okf-relate/blob/main/docs/relate.md#use-cases--workflows)). 
2. The MCP functionality to allow easy markdown to knowledge base for anyone to easily create, update, and share their knowledge and with fast retrieval.  
3. The MCP App adds to the OKF workflows for people for inspection and deeper analysis of their bundles that are not yet in the MCP tools. 
4. Converting the RelateDB v1.5.0 `docs/` into a compliant OKF bundle for an example in the repo as a Software Factory use case. 
5. Building this as a standalone CLI allows the export feature to be used to package the single `.rl` graph to retain on the `relate` CLI and ecosystem.

## What we learned

1. The `relatedb` embedded graph engine sdk and utility to easily make additional graph-backed workflows available without requiring a separate database service. 
2. Rust-backed libraries + CGO bridge and how to create workspaces
3. MCP App creation and extension development


## What's next for OKF-Relate

Next, we want to make releases easier to install across supported platforms,
including packaging the matching Relate native libraries with multi-architecture
CLI builds. We also plan to expand the example workflows and continue improving
how users explore and query their own OKF bundles. Contribute as much of the workflows and MCP App back to the OKF-go repository.

## Use Cases & Workflows

1. [Wiki-as-a-File](https://github.com/jexp/relate-ideas/blob/main/Project/wiki-as-a-file.md).
2. [Community Use Cases](https://github.com/open-knowledge-format/open-knowledge-format/pulls?q=is%3Apr+state%3Aopen+usecases)
3. ML/AIOps and Evaluation

Generating the artifacts and documentaiton between runs in the OKF-compliant format allows to graph the artifacts for lineage. A good example of this is the [WikiSkill](https://arxiv.org/abs/2608.27454) idea, where the PURPOSE, patterns*.md, and SKILL.md are all coupled between iterations and runs. This tracks where the skills have versions and the wikiskill agents just need to produces the of the OKF concepts for lineage with extensions to be queried. 

4. Software Factory Tracking

Engineering knowledge is often spread across specifications, architecture
decision records (ADRs), design documents, plans, and review notes. Although
Markdown makes this material easy to write and review, the relationships
between concepts can be hard for an agent or engineer to follow reliably.
OKF-Relate turns an OKF bundle into a graph of bundles, concepts, and
resolvable local links. That gives agents a structured way to search and
assemble related context from the source documentation.

The larger [`relatedb-okf-docs` example](../testdata/bundles/relatedb-okf-docs/index.md)
shows the software-factory use case with API specifications, ADRs, design and
research material, tests, and PR-description guidance. The corpus was pulled
from the [official Relate v1.5.0 source](https://github.com/relatedb/relate/tree/v1.5.0).
The small [sample bundle](../testdata/bundles/sample/index.md) and this
project's own [OKF documentation bundle](index.md) are also runnable examples.

> Export the subgraph of specific concepts (ADR, Reviewers) to reduce token costs for lowering agent context bloat
> Query the current requirements and specs that have been superseded or deprecated
> Additional workflows for reviewerings that are still looking at specs where the OKF Concepts are in "draft" or not been validated by a person


## How the project maps to judging criteria

The rules score entries on Relate and connected context (30 points),
functionality and completeness (25), usefulness (20), documentation and
reproducibility (15), and creativity (10). This project's goal is to make the
Relate graph relationships central to the use case: concepts link to their
bundle and resolvable local references link concepts to one another. The
[getting-started guide](how.md) provides commands and example bundles so a
reviewer can explore the MCP and export workflows.

For an actual submission, verify that the repository is public and has the
required `relate` topic, provide the demo, and state which tools were used.
The repository is licensed under Apache-2.0. Do not include real credentials
or sensitive/regulated data in an entry; the included bundles are examples.

## RelateDB product context

Relate is an embedded graph database; it runs in the application process,
with the graph held in memory and durable commits written to its store. This
project uses the Relate Go client to make the graph directly available to its
MCP and export workflows, rather than relying on a separate database service.
See the official [Where Relate fits](https://relatedb.ai/docs/concepts/where-relate-fits/)
guide for its strengths and limitations.

### RelateDB CLI examples

You can inspect a persistent graph with the `relate` command-line tool:

**Serving the Graph:**

- **Bolt TCP:** `relate serve --database ./graph/my_graph.rl --bolt 7687 --read-only`
- **HTTP API:** `relate serve --database ./graph/my_graph.rl --http 8851 --read-only`

**Usage Examples:**

- To find graph nodes: `relate query "MATCH (n) RETURN n LIMIT 5"`
- To check graph schema: `relate schema --database ./graph/my_graph.rl`
