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

## The problem and this project's approach

OKF-Relate is a cli command that turns an [Open Knowledge Format (OKF)](https://github.com/open-knowledge-format/open-knowledge-format/) knowledge bundle into a
RelateDB graph that agents and developers can explore through MCP or persist
as a `.rl` database file.

This project uses the Relate Go sdk and embedded graph engine to store and
query this graph. The in-memory graph is exposed through MCP where agent tools are exposed to ask questions about the OKF bundle. Additionally, there is an export to create one `.rl` for the entire okf bundle.

The MCP knowledge-base tools returns matching concepts via a dedicated schema and Cypher execution on the graph-assembled context.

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

## Relate product context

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
