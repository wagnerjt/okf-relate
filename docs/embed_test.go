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
		"The receipt fields declared by each computation are:",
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
