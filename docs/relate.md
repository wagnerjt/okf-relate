---
type: Info
title: Relate Hackathon
description: "Information related to the relatedb cli and hackathon."
tags: ["hackathon", "info"]
status: "draft"
generated:
  by: "agent/okf-skill"
  at: "2026-12-02T12:00:00Z"

verified:
  - by: "human:wagnerjt"
    at: "2026-12-02T12:20:00Z"
---

## Relate Service CLI Commands

You can manage and interact with the graph store using the `relate` command-line tool. These commands are essential for operational tasks.

**Serving the Graph:**

- **Bolt TCP:**
  `relate serve --database ./graph/my_graph.rl --bolt 7687 --read-only`
- **HTTP API:**
  `relate serve --database ./graph/my_graph.rl --http 8851 --read-only`
- **MCP Endpoint:**
  `relate serve --database ./graph/my_graph.rl --read-only --mcp 8080` (Enables Model Context Protocol interaction)
  > Give me the top 5 nodes

**Usage Examples:**

- To find specific graph nodes: `relate query "MATCH (n) RETURN n LIMIT 5"`
- To check graph schema: `relate schema --database ./graph/my_graph.rl`

Hackathon page - https://relate.devpost.com/
Rules - https://relate.devpost.com/rules
when - https://relatedb.ai/docs/concepts/where-relate-fits/
