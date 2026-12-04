package relatedb

import (
	"context"
	"strings"
	"testing"

	embeddedDocs "github.com/wagnerjt/okf-relate/docs"
)

func TestBindAttestedComputationParameters(t *testing.T) {
	computations, err := embeddedDocs.GraphAttestedComputations()
	if err != nil {
		t.Fatal(err)
	}
	computation, err := findAttestedComputation(computations, "Filter concepts by tag")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := bindAttestedComputationParameters(computation, nil, mcpBundleID); err == nil ||
		!strings.Contains(err.Error(), `required parameter "tag" is missing`) {
		t.Fatalf("missing required tag returned %v", err)
	}

	if _, err := bindAttestedComputationParameters(computation, map[string]any{"unexpected": "value"}, mcpBundleID); err == nil ||
		!strings.Contains(err.Error(), `does not declare parameter "unexpected"`) {
		t.Fatalf("undeclared parameter returned %v", err)
	}

	if _, err := bindAttestedComputationParameters(computation, map[string]any{"tag": 7}, mcpBundleID); err == nil ||
		!strings.Contains(err.Error(), "expected string") {
		t.Fatalf("invalid tag type returned %v", err)
	}

	if _, err := bindAttestedComputationParameters(computation, map[string]any{"tag": "music", "bundleId": "other"}, mcpBundleID); err == nil ||
		!strings.Contains(err.Error(), "cannot be overridden") {
		t.Fatalf("caller-provided bundleId returned %v", err)
	}

	bound, err := bindAttestedComputationParameters(computation, map[string]any{"tag": "music"}, mcpBundleID)
	if err != nil {
		t.Fatal(err)
	}
	if bound["bundleId"] != mcpBundleID || bound["tag"] != "music" {
		t.Fatalf("unexpected bound parameter values: %#v", bound)
	}
}

func TestBindAttestedComputationAllowsMissingOptionalParameters(t *testing.T) {
	computations, err := embeddedDocs.GraphAttestedComputations()
	if err != nil {
		t.Fatal(err)
	}
	computation, err := findAttestedComputation(computations, "combine-concept-filters")
	if err != nil {
		t.Fatal(err)
	}

	bound, err := bindAttestedComputationParameters(computation, map[string]any{
		"status":       "stable",
		"includeStale": false,
		"now":          "2026-12-03T21:48:22Z",
	}, mcpBundleID)
	if err != nil {
		t.Fatal(err)
	}
	if bound["type"] != nil || bound["tag"] != nil || bound["includeStale"] != false || bound["now"] == nil {
		t.Fatalf("unexpected optional parameter binding: %#v", bound)
	}
}

func TestRunAttestedComputationUsesEmbeddedReadQuery(t *testing.T) {
	server, err := NewMCPServer(bundlePath)
	if err != nil {
		t.Fatal(err)
	}
	defer server.Close()

	_, result, err := server.handleRunAttestedComputation(context.Background(), nil, RunAttestedComputationArgs{
		Name: "list-concepts-in-bundle",
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.ID != "computations/graph/list-concepts-in-bundle" ||
		result.Receipt.Parameters["bundleId"] != mcpBundleID ||
		!strings.HasPrefix(result.Receipt.QueryHash, "sha256:") ||
		result.Receipt.ExecutionID == "" {
		t.Fatalf("unexpected computation result: %#v", result)
	}
	if len(result.Receipt.Result.Columns) == 0 || len(result.Receipt.Result.Rows) == 0 {
		t.Fatalf("computation returned no columns or rows: %#v", result.Receipt.Result)
	}
}

func TestRunAttestedComputationRejectsUnknownNames(t *testing.T) {
	_, err := findAttestedComputation(nil, "MATCH (n) RETURN n")
	if err == nil || !strings.Contains(err.Error(), "no embedded Attested Computation matches") {
		t.Fatalf("unknown computation name returned %v", err)
	}
}

func TestListAttestedComputationsFiltersByName(t *testing.T) {
	_, result, err := (&Server{}).handleListAttestedComputations(
		context.Background(),
		nil,
		ListAttestedComputationsArgs{Name: "filter-by-tag"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Computations) != 1 ||
		result.Computations[0].Name != "filter-by-tag" ||
		!strings.Contains(result.Computations[0].Query, "$tag") {
		t.Fatalf("unexpected filtered computations: %#v", result.Computations)
	}
}
