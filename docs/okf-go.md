---
type: "Integration"
title: "OKF-Go SDK integration"
description: "How OKF-Relate reuses the upstream OKF-Go SDK and uses RelateDB and Cypher for graph storage and queries."
tags: ["okf-go", "sdk", "relatedb", "cypher", "acknowledgment"]
status: "draft"
generated:
  by: "agent/okf-skill"
  at: "2026-12-03T18:59:42Z"
sources:
  - id: "okf-go"
    resource: "https://github.com/abcubed3/okf/"
    title: "OKF-Go"
    author: "Abdul Salam (@abcubed3)"
---

# OKF-Go SDK integration

Thank you to Abdul Salam (`abcubed3`) for creating and maintaining
[OKF-Go](https://github.com/abcubed3/okf/) and for the substantial prior art,
engineering effort, and tooling he has contributed to the OKF ecosystem.[^okf-go]
This project depends on `github.com/abcubed3/okf` v1.0.16.

## What this project reuses

OKF-Relate uses the SDK's bundle and concept models and `parser.ParseBundle`
to read an OKF directory. It also reuses the SDK's assembly types and
`assembly.AssembleContext` for bounded context construction.

## What RelateDB replaces

RelateDB is the graph runtime for both workflows: MCP creates an in-memory
Relate store, while `export relate` writes a persistent `.rl` graph. Cypher
creates and reads `:Bundle` and `:Concept` nodes, `CONTAINS` and `LINKS_TO`
relationships, and the full-text search index. This replaces using an
SDK-owned in-memory concept graph as the application's graph store and query
layer.

The context-assembly algorithm is a deliberate exception: `assemble_context`
and the context stage of `ask_knowledge_base` load concepts and links from
Relate with Cypher, adapt those results to the SDK's `ConceptGraph`, then use
the SDK's bounded BFS assembler. RelateDB/Cypher own persistence and graph
queries; OKF-Go still supplies the final BFS context assembly.

[^okf-go]: [OKF-Go source repository](https://github.com/abcubed3/okf/), by Abdul Salam (`abcubed3`).
