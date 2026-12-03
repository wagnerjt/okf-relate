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

	for _, want := range []string{
		"### Combine concept filters",
		"Filters concepts in one bundle by optional type and tag, required status, and freshness.",
		"MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept)",
		"### Relate Cypher query executor contract",
		"### Relate read-query receipt attester contract",
		"The receipt fields declared by each computation are:",
	} {
		if !strings.Contains(markdown, want) {
			t.Errorf("GraphHelpMarkdown() missing %q", want)
		}
	}

	computationsStart := strings.Index(markdown, "## Attested Computations")
	referencesStart := strings.Index(markdown, "## Execution and Attestation References")
	if computationsStart < 0 || referencesStart < 0 {
		t.Fatal("GraphHelpMarkdown() is missing a computation or reference section")
	}
	if count := strings.Count(markdown[computationsStart:referencesStart], "\n### "); count != 15 {
		t.Errorf("GraphHelpMarkdown() included %d computation sections, want 15", count)
	}
}
