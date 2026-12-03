package docs

import (
	"strings"
	"testing"
)

func TestGraphHelpMarkdownIncludesEmbeddedComputationsAndReferences(t *testing.T) {
	markdown, err := GraphHelpMarkdown()
	if err != nil {
		t.Fatal(err)
	}
	computations, err := GraphComputationsMarkdown()
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(GraphSpecMarkdown, "## Attested Computations") {
		t.Fatal("GraphSpecMarkdown() unexpectedly includes the computations section")
	}

	for _, want := range []string{
		"### Combine concept filters",
		"Filters concepts in one bundle by optional type and tag, required status, and freshness.",
		"MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept)",
		"### Relate Cypher query executor contract",
		"### Relate read-query receipt attester contract",
		"The tool returns these receipt fields:",
	} {
		if !strings.Contains(computations, want) {
			t.Errorf("GraphComputationsMarkdown() missing %q", want)
		}
		if !strings.Contains(markdown, want) {
			t.Errorf("GraphHelpMarkdown() missing %q", want)
		}
	}

	referencesStart := strings.Index(computations, "## Execution and Attestation References")
	if !strings.HasPrefix(computations, "## Attested Computations") || referencesStart < 0 {
		t.Fatal("GraphComputationsMarkdown() is missing a computation or reference section")
	}
	if count := strings.Count(computations[:referencesStart], "\n### "); count != 15 {
		t.Errorf("GraphComputationsMarkdown() included %d computation sections, want 15", count)
	}
}

func TestGraphAttestedComputationsExtractsExecutablePayload(t *testing.T) {
	computations, err := GraphAttestedComputations()
	if err != nil {
		t.Fatal(err)
	}
	if len(computations) != 15 {
		t.Fatalf("got %d graph computations, want 15", len(computations))
	}

	for _, computation := range computations {
		if computation.Name != "filter-by-tag" {
			continue
		}
		if computation.ID != "computations/graph/filter-by-tag" ||
			computation.Title != "Filter concepts by tag" ||
			len(computation.Parameters) != 2 ||
			computation.Parameters[0] != (GraphComputationParameter{Name: "bundleId", Type: "string", Required: true}) ||
			computation.Parameters[1] != (GraphComputationParameter{Name: "tag", Type: "string", Required: true}) ||
			!strings.Contains(computation.Query, "$bundleId") ||
			!strings.Contains(computation.Query, "$tag") {
			t.Fatalf("unexpected filter-by-tag payload: %#v", computation)
		}
		return
	}
	t.Fatal("filter-by-tag payload not found")
}
