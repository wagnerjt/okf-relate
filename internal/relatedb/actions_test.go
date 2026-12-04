package relatedb

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	okfbundle "github.com/abcubed3/okf/pkg/bundle"
	"github.com/abcubed3/okf/pkg/parser"
	relate "github.com/relatedb/relate/clients/go"
)

const (
	bundlePath = "../../testdata/bundles/sample"
	bundleID   = "sample"
	graphPath  = "../../graph/my_graph.rl"
)

func TestConceptProperties(t *testing.T) {
	concept := &okfbundle.Concept{
		ID:   "tables/users",
		Path: "tables/users.md",
		Frontmatter: okfbundle.Frontmatter{
			Type:  "BigQuery Table",
			Title: "Users Table",
			Desc:  "User records",
			Tags:  []string{"users", "ecommerce"},
		},
		Body: "# Users",
	}

	properties, err := conceptProperties("sample", "", concept)
	if err != nil {
		t.Fatal(err)
	}
	if properties["conceptKey"] != "sample:tables/users" ||
		properties["conceptId"] != "tables/users" ||
		properties["type"] != "BigQuery Table" ||
		properties["status"] != "stable" {
		t.Fatalf("unexpected concept properties: %#v", properties)
	}
	if !strings.Contains(properties["frontmatterYaml"].(string), "title: Users Table") {
		t.Fatalf("frontmatter was not retained: %q", properties["frontmatterYaml"])
	}
	if properties["contentHash"] == "" {
		t.Fatal("content hash is empty")
	}
}

func TestConceptLinksResolvesOnlyInBundleConcepts(t *testing.T) {
	source := &okfbundle.Concept{
		ID:   "playbooks/cleanup",
		Path: "playbooks/cleanup.md",
		Body: `See [Orders](../tables/orders.md#recent), [broken](missing.md), [external](https://example.com), and [remote](hub://stripe/api/charge).`,
	}
	concepts := map[string]*okfbundle.Concept{
		"playbooks/cleanup": source,
		"tables/orders":     {ID: "tables/orders", Path: "tables/orders.md"},
	}

	links := conceptLinks(source, concepts)
	if len(links) != 1 {
		t.Fatalf("got %d links, want one in-bundle link: %#v", len(links), links)
	}
	if links[0].targetID != "tables/orders" || links[0].fragment != "recent" {
		t.Fatalf("unexpected resolved link: %#v", links[0])
	}
}

func TestConceptLinksResolvesAttestedComputationReferences(t *testing.T) {
	source := &okfbundle.Concept{
		ID:   "computations/filter-by-status",
		Path: "computations/filter-by-status.md",
		Frontmatter: okfbundle.Frontmatter{
			Computation: "/computations/graph/filter-by-status-query.md",
			Executor:    &okfbundle.Executor{Resource: "/references/executors/relate-cypher.md"},
			Attester:    &okfbundle.Attester{Resource: "/references/attesters/relate-query-receipt.md"},
			Sources: []okfbundle.Source{
				{ID: "graph-spec", Resource: "/references/specs/graph-model.md"},
				{ID: "external", Resource: "https://example.com/spec"},
			},
		},
	}
	concepts := map[string]*okfbundle.Concept{
		source.ID: source,
		"computations/graph/filter-by-status-query": {
			ID: "computations/graph/filter-by-status-query", Path: "computations/graph/filter-by-status-query.md",
		},
		"references/executors/relate-cypher": {
			ID: "references/executors/relate-cypher", Path: "references/executors/relate-cypher.md",
		},
		"references/attesters/relate-query-receipt": {
			ID: "references/attesters/relate-query-receipt", Path: "references/attesters/relate-query-receipt.md",
		},
		"references/specs/graph-model": {
			ID: "references/specs/graph-model", Path: "references/specs/graph-model.md",
		},
	}

	links := conceptLinks(source, concepts)
	if len(links) != 4 {
		t.Fatalf("got %d attested-computation links, want 4: %#v", len(links), links)
	}
	want := []string{
		"computations/graph/filter-by-status-query",
		"references/executors/relate-cypher",
		"references/attesters/relate-query-receipt",
		"references/specs/graph-model",
	}
	for i, link := range links {
		if link.targetID != want[i] {
			t.Errorf("link %d targets %q, want %q", i, link.targetID, want[i])
		}
	}
}

func TestCreateBundleGraphUpsertsParsedSample(t *testing.T) {
	bundle, err := parser.ParseBundle(context.Background(), bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	db, err := relate.Open(filepath.Join(t.TempDir(), "sample.rl"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	conn, err := db.Connect()
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	for range 2 {
		if err := createBundleGraph(conn, bundle, bundleID); err != nil {
			t.Fatal(err)
		}
	}

	graphBundle, found, err := queryStoredBundle(conn, bundleID)
	if err != nil {
		t.Fatal(err)
	}
	if !found || graphBundle.Title != bundle.Title || graphBundle.Description != bundle.Description ||
		graphBundle.OKFVersion != bundle.OKFVersion || graphBundle.License != bundle.License {
		t.Fatalf("unexpected stored bundle metadata: %#v, found=%t", graphBundle, found)
	}

	result, err := conn.Query(`
		MATCH (b:Bundle {bundleId: 'sample'})-[:CONTAINS]->(c:Concept)
		RETURN count(c)
	`)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := result.Rows[0][0], int64(len(bundle.Concepts)); got != want {
		t.Fatalf("got %v contained concepts, want %d", got, want)
	}

	result, err = conn.Query(`
		MATCH (:Concept)-[r:LINKS_TO]->(:Concept)
		RETURN count(r)
	`)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := result.Rows[0][0].(int64); !ok || got != 6 {
		t.Fatalf("got %#v in-bundle Markdown links after two imports, want 6", result.Rows[0][0])
	}

	concepts, err := listStoredConcepts(conn, bundleID, false)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(concepts), len(bundle.Concepts); got != want {
		t.Fatalf("got %d queried concepts, want %d", got, want)
	}

	matches, err := searchStoredConceptMatches(conn, bundleID, "customer demographics")
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) == 0 || matches[0].ID != "tables/users" {
		t.Fatalf("full-text search returned unexpected matches: %#v", matches)
	}

	results, err := searchStoredConcepts(conn, bundleID, "demographic", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) == 0 || results[0].ID != "tables/users" {
		t.Fatalf("search did not return tables/users: %#v", results)
	}

	concept, exists, err := getStoredConcept(conn, bundleID, "tables/users")
	if err != nil {
		t.Fatal(err)
	}
	if !exists || concept.Path != "tables/users.md" || concept.BodyMarkdown == "" {
		t.Fatalf("unexpected stored concept: %#v, exists=%t", concept, exists)
	}
	document, err := storedConceptDocument(*concept)
	if err != nil {
		t.Fatal(err)
	}
	original, exists := bundle.GetConcept("tables/users")
	if !exists {
		t.Fatal("tables/users missing from parsed bundle")
	}
	if got, want := len(document.Citations), len(original.Citations); got != want {
		t.Fatalf("got %d stored citations, want %d", got, want)
	}
	for i, citation := range document.Citations {
		if citation != original.Citations[i] {
			t.Fatalf("stored citation %d = %#v, want %#v", i, citation, original.Citations[i])
		}
	}
	if got, want := concept.ResolvedQuery, original.ResolvedQuery(bundle.Path); got != want {
		t.Fatalf("stored resolved query = %q, want %q", got, want)
	}

	graph, err := loadStoredAssemblyGraph(conn, bundleID)
	if err != nil {
		t.Fatal(err)
	}
	if got, want := len(graph.Nodes), len(bundle.Concepts); got != want {
		t.Fatalf("got %d graph nodes, want %d", got, want)
	}
	linkCount := 0
	for _, node := range graph.Nodes {
		linkCount += len(node.OutLinks)
	}
	if linkCount != 6 {
		t.Fatalf("got %d links in the loaded graph, want 6", linkCount)
	}
}

func TestMCPGraphToolsQueryRelateStore(t *testing.T) {
	server, err := NewMCPServer(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	_, listed, err := server.handleListConcepts(context.Background(), nil, ListConceptsArgs{})
	if err != nil {
		t.Fatal(err)
	}
	if len(listed.Concepts) == 0 {
		t.Fatal("list_concepts returned no concepts")
	}

	_, searched, err := server.handleSearchConcepts(context.Background(), nil, SearchConceptsArgs{Query: "demographic"})
	if err != nil {
		t.Fatal(err)
	}
	if len(searched.Concepts) == 0 || searched.Concepts[0].ID != "tables/users" {
		t.Fatalf("search_concepts returned unexpected results: %#v", searched.Concepts)
	}

	_, concept, err := server.handleGetConcept(context.Background(), nil, GetConceptArgs{ID: "tables/users"})
	if err != nil {
		t.Fatal(err)
	}
	if concept.Path != "tables/users.md" || concept.Body == "" {
		t.Fatalf("get_concept returned unexpected result: %#v", concept)
	}

	_, assembled, err := server.handleAssembleContext(context.Background(), nil, AssembleContextArgs{ID: "tables/users"})
	if err != nil {
		t.Fatal(err)
	}
	if len(assembled.Nodes) == 0 || !strings.Contains(assembled.Context, "tables/users") {
		t.Fatalf("assemble_context returned unexpected result: %#v", assembled)
	}

	_, queried, err := server.handleAskKnowledgeBase(context.Background(), nil, AskKnowledgeBaseArgs{Query: "customer demographics"})
	if err != nil {
		t.Fatal(err)
	}
	if queried.SeedConcept != "tables/users" || len(queried.MatchedConcepts) == 0 ||
		queried.MatchedConcepts[0] != "tables/users" ||
		!strings.Contains(queried.Context, "Matched concept IDs:") ||
		!strings.Contains(queried.Context, "tables/users") ||
		len(queried.Context) > maxAskContextCharacters {
		t.Fatalf("ask_knowledge_base returned unexpected graph results: %#v", queried)
	}

	_, noMatches, err := server.handleAskKnowledgeBase(context.Background(), nil, AskKnowledgeBaseArgs{Query: "zzqxyznonexistentterm"})
	if err != nil {
		t.Fatal(err)
	}
	if noMatches.SeedConcept != "" || len(noMatches.MatchedConcepts) != 0 ||
		noMatches.Context != "No concepts matched the query." {
		t.Fatalf("unexpected result for unmatched query: %#v", noMatches)
	}
}

func TestMCPHealthAndReadyEndpoints(t *testing.T) {
	unreadyHandler := (&Server{}).httpHandler()

	healthResponse := httptest.NewRecorder()
	unreadyHandler.ServeHTTP(healthResponse, httptest.NewRequest(http.MethodGet, "/health", nil))
	if healthResponse.Code != http.StatusOK {
		t.Fatalf("/health returned %d, want %d", healthResponse.Code, http.StatusOK)
	}

	unreadyResponse := httptest.NewRecorder()
	unreadyHandler.ServeHTTP(unreadyResponse, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if unreadyResponse.Code != http.StatusServiceUnavailable {
		t.Fatalf("/ready before loading returned %d, want %d", unreadyResponse.Code, http.StatusServiceUnavailable)
	}

	server, err := NewMCPServer(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	readyResponse := httptest.NewRecorder()
	server.httpHandler().ServeHTTP(readyResponse, httptest.NewRequest(http.MethodGet, "/ready", nil))
	if readyResponse.Code != http.StatusOK {
		t.Fatalf("/ready after loading returned %d, want %d", readyResponse.Code, http.StatusOK)
	}
}
