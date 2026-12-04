package relatedb

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/abcubed3/okf/pkg/bundle"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMCPAppGraphResourceIncludesAttestedReferenceEdges(t *testing.T) {
	testBundle := &bundle.Bundle{
		Title: "Test bundle",
		Concepts: map[string]*bundle.Concept{
			"computations/filter-by-status": {
				ID:   "computations/filter-by-status",
				Path: "computations/filter-by-status.md",
				Frontmatter: bundle.Frontmatter{
					Type:        "Attested Computation",
					Computation: "/computations/graph/filter-by-status-query.md",
					Executor:    &bundle.Executor{Resource: "/references/executors/relate-cypher.md"},
					Attester:    &bundle.Attester{Resource: "/references/attesters/relate-query-receipt.md"},
					Sources:     []bundle.Source{{ID: "graph-spec", Resource: "/references/specs/graph-model.md"}},
				},
			},
			"computations/graph/filter-by-status-query": {
				ID: "computations/graph/filter-by-status-query", Path: "computations/graph/filter-by-status-query.md",
				Frontmatter: bundle.Frontmatter{Type: "Computation"},
			},
			"references/executors/relate-cypher": {
				ID: "references/executors/relate-cypher", Path: "references/executors/relate-cypher.md",
				Frontmatter: bundle.Frontmatter{Type: "Executor"},
			},
			"references/attesters/relate-query-receipt": {
				ID: "references/attesters/relate-query-receipt", Path: "references/attesters/relate-query-receipt.md",
				Frontmatter: bundle.Frontmatter{Type: "Attester"},
			},
			"references/specs/graph-model": {
				ID: "references/specs/graph-model", Path: "references/specs/graph-model.md",
				Frontmatter: bundle.Frontmatter{Type: "Specification"},
			},
		},
	}
	database, err := openBundleStore(testBundle, "test")
	if err != nil {
		t.Fatal(err)
	}
	defer database.Close()

	conn, err := database.Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	payload, err := buildGraphResourcePayload(conn, "test")
	if err != nil {
		t.Fatal(err)
	}
	if len(payload.Edges) != 4 {
		t.Fatalf("got %d graph resource edges, want 4: %#v", len(payload.Edges), payload.Edges)
	}
	targets := make(map[string]bool)
	for _, edge := range payload.Edges {
		if edge.From != "computations/filter-by-status" {
			t.Errorf("edge starts at %q, want computations/filter-by-status", edge.From)
		}
		targets[edge.To] = true
	}
	for _, target := range []string{
		"computations/graph/filter-by-status-query",
		"references/executors/relate-cypher",
		"references/attesters/relate-query-receipt",
		"references/specs/graph-model",
	} {
		if !targets[target] {
			t.Errorf("graph resource is missing edge to %q", target)
		}
	}
}

func TestMCPAppGraphResourceAndToolTriggers(t *testing.T) {
	server, err := NewMCPServer(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	serverTransport, clientTransport := sdk.NewInMemoryTransports()
	serverSession, err := server.sdkServer.Connect(context.Background(), serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer serverSession.Close()

	client := sdk.NewClient(&sdk.Implementation{Name: "test-client", Version: "1.0"}, nil)
	clientSession, err := client.Connect(context.Background(), clientTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer clientSession.Close()
	if _, ok := clientSession.InitializeResult().Capabilities.Extensions[mcpAppExtensionID]; !ok {
		t.Fatal("server did not advertise the MCP Apps extension")
	}

	tools, err := clientSession.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	runComputationToolFound := false
	listComputationsToolFound := false
	for _, tool := range tools.Tools {
		if tool.Name == "run_attested_computation" {
			runComputationToolFound = true
		}
		if tool.Name == "list_attested_computations" {
			listComputationsToolFound = true
		}
		wantTrigger := tool.Name == "list_concepts" || tool.Name == "search_concepts"
		wantAppVisible := wantTrigger || tool.Name == "get_concept" ||
			tool.Name == "run_attested_computation" || tool.Name == "list_attested_computations"
		uiMeta, hasUI := tool.Meta["ui"].(map[string]any)
		if hasUI != wantAppVisible {
			t.Errorf("tool %q has MCP App metadata = %t, want %t", tool.Name, hasUI, wantAppVisible)
		}
		if !hasUI {
			continue
		}
		resourceURI, triggersUI := uiMeta["resourceUri"]
		if triggersUI != wantTrigger {
			t.Errorf("tool %q has UI resource trigger = %t, want %t", tool.Name, triggersUI, wantTrigger)
		}
		if wantTrigger {
			if resourceURI != explorerAppURI {
				t.Errorf("tool %q UI resource is %v, want %q", tool.Name, resourceURI, explorerAppURI)
			}
		}
		if tool.Name == "get_concept" {
			if _, triggersUI := uiMeta["resourceUri"]; triggersUI {
				t.Errorf("get_concept unexpectedly opens the MCP App")
			}
		}
		if wantTrigger || tool.Name == "get_concept" {
			visibility, ok := uiMeta["visibility"].([]any)
			if !ok || len(visibility) != 2 || visibility[0] != "model" || visibility[1] != "app" {
				t.Errorf("tool %q UI visibility is %v, want [model app]", tool.Name, uiMeta["visibility"])
			}
		}
		if tool.Name == "run_attested_computation" || tool.Name == "list_attested_computations" {
			visibility, ok := uiMeta["visibility"].([]any)
			if !ok || len(visibility) != 1 || visibility[0] != "app" {
				t.Errorf("tool %q visibility is %v, want [app]", tool.Name, uiMeta["visibility"])
			}
			if _, triggersUI := uiMeta["resourceUri"]; triggersUI {
				t.Errorf("tool %q unexpectedly opens the MCP App", tool.Name)
			}
		}
	}
	if !runComputationToolFound {
		t.Fatal("run_attested_computation tool is not registered")
	}
	if !listComputationsToolFound {
		t.Fatal("list_attested_computations tool is not registered")
	}

	graphResult, err := clientSession.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: graphResourceURI})
	if err != nil {
		t.Fatal(err)
	}
	if len(graphResult.Contents) != 1 {
		t.Fatalf("graph resource returned %d contents, want 1", len(graphResult.Contents))
	}
	var graph graphResourcePayload
	if err := json.Unmarshal([]byte(graphResult.Contents[0].Text), &graph); err != nil {
		t.Fatalf("decode graph resource: %v", err)
	}
	if len(graph.Nodes) == 0 || len(graph.Edges) != 6 {
		t.Fatalf("graph resource has %d nodes and %d edges, want nodes and 6 edges", len(graph.Nodes), len(graph.Edges))
	}
	foundUserNode := false
	for _, node := range graph.Nodes {
		if node.ID == "tables/users" {
			foundUserNode = true
			break
		}
	}
	if !foundUserNode {
		t.Fatal("graph resource does not include tables/users")
	}

	schemaResult, err := clientSession.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: schemaResourceURI})
	if err != nil {
		t.Fatal(err)
	}
	var schema liveGraphSchema
	if err := json.Unmarshal([]byte(schemaResult.Contents[0].Text), &schema); err != nil {
		t.Fatalf("decode live schema resource: %v", err)
	}
	if len(schema.Nodes) != 2 || schema.Nodes[0].Label != "Bundle" || schema.Nodes[0].Count != 1 ||
		schema.Nodes[1].Label != "Concept" || schema.Nodes[1].Count == 0 {
		t.Fatalf("unexpected live schema nodes: %#v", schema.Nodes)
	}
	if len(schema.Relationships) != 2 || schema.Relationships[0].Type != "CONTAINS" ||
		schema.Relationships[0].Count != int64(len(graph.Nodes)) ||
		schema.Relationships[1].Type != "LINKS_TO" || schema.Relationships[1].Count != 6 {
		t.Fatalf("unexpected live schema relationships: %#v", schema.Relationships)
	}

	specResult, err := clientSession.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: specResourceURI})
	if err != nil {
		t.Fatal(err)
	}
	if len(specResult.Contents) != 1 || specResult.Contents[0].MIMEType != "text/markdown" ||
		!strings.Contains(specResult.Contents[0].Text, "## Recommended Graph") ||
		!strings.Contains(specResult.Contents[0].Text, "(:Bundle)-[:CONTAINS]->(:Concept)") ||
		strings.Contains(specResult.Contents[0].Text, "## Attested Computations") {
		t.Fatal("graph specification resource is missing expected Markdown content")
	}

	computationsResult, err := clientSession.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: computationsURI})
	if err != nil {
		t.Fatal(err)
	}
	if len(computationsResult.Contents) != 1 || computationsResult.Contents[0].MIMEType != "text/markdown" ||
		!strings.Contains(computationsResult.Contents[0].Text, "## Attested Computations") ||
		!strings.Contains(computationsResult.Contents[0].Text, "## Execution and Attestation References") {
		t.Fatal("computations resource is missing computation or reference sections")
	}

	appResult, err := clientSession.ReadResource(context.Background(), &sdk.ReadResourceParams{URI: explorerAppURI})
	if err != nil {
		t.Fatal(err)
	}
	if len(appResult.Contents) != 1 || appResult.Contents[0].MIMEType != mcpAppMIMEType {
		t.Fatalf("explorer resource returned unexpected contents: %#v", appResult.Contents)
	}
	appHTML := appResult.Contents[0].Text
	if !containsAll(appHTML, `id="view-explorer"`, "OKFGraph", "okf://graph.json", "okf://schema.json", "okf://graph-spec", "okf://computations", `id="help-tab-computations"`, `id="help-computations-pane"`, `class="ctrl-btn help-btn"`) {
		t.Fatal("explorer resource is missing expected embedded app content")
	}
	if strings.Contains(appHTML, `id="view-qa"`) || strings.Contains(appHTML, `id="view-skill"`) ||
		strings.Contains(appHTML, `id="view-governance"`) || strings.Contains(appHTML, `id="view-assembler"`) {
		t.Fatal("explorer resource includes unused app pages")
	}
	themeIndex := strings.Index(appHTML, `id="theme-btn"`)
	dividerIndex := strings.Index(appHTML, `class="header-divider"`)
	refreshIndex := strings.Index(appHTML, `id="refresh-btn"`)
	if themeIndex < 0 || dividerIndex < 0 || refreshIndex < 0 ||
		themeIndex >= dividerIndex || dividerIndex >= refreshIndex {
		t.Fatal("theme, divider, and refresh controls are not ordered as expected")
	}
}

func containsAll(text string, snippets ...string) bool {
	for _, snippet := range snippets {
		if !strings.Contains(text, snippet) {
			return false
		}
	}
	return true
}
