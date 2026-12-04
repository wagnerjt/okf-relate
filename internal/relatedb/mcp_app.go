package relatedb

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"github.com/abcubed3/okf/pkg/bundle"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	relate "github.com/relatedb/relate/clients/go"
	embeddedDocs "github.com/wagnerjt/okf-relate/docs"
	"github.com/wagnerjt/okf-relate/internal/relatedb/ui"
	"gopkg.in/yaml.v3"
)

const (
	mcpAppExtensionID = "io.modelcontextprotocol/ui"
	mcpAppMIMEType    = "text/html;profile=mcp-app"
	explorerAppURI    = "ui://okf/explorer"
	graphResourceURI  = "okf://graph.json"
	schemaResourceURI = "okf://schema.json"
	specResourceURI   = "okf://graph-spec"
	computationsURI   = "okf://computations"
)

type liveSchemaNode struct {
	Label string `json:"label"`
	Count int64  `json:"count"`
}

type liveSchemaRelationship struct {
	Type  string `json:"type"`
	From  string `json:"from"`
	To    string `json:"to"`
	Count int64  `json:"count"`
}

type liveGraphSchema struct {
	Nodes         []liveSchemaNode         `json:"nodes"`
	Relationships []liveSchemaRelationship `json:"relationships"`
}

type graphResourceNode struct {
	ID           string   `json:"id"`
	Type         string   `json:"type"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Tags         []string `json:"tags,omitempty"`
	Status       string   `json:"status,omitempty"`
	TrustTier    string   `json:"trust_tier,omitempty"`
	SupersededBy string   `json:"superseded_by,omitempty"`
	Stale        bool     `json:"stale"`
	StaleAfter   string   `json:"stale_after,omitempty"`
	Runtime      string   `json:"runtime,omitempty"`
}

type graphResourceEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type graphResourcePayload struct {
	Title       string              `json:"title"`
	Description string              `json:"description,omitempty"`
	OKFVersion  string              `json:"okf_version,omitempty"`
	License     string              `json:"license,omitempty"`
	Nodes       []graphResourceNode `json:"nodes"`
	Edges       []graphResourceEdge `json:"edges"`
	Types       []string            `json:"types"`
	Tags        []string            `json:"tags"`
}

func mcpAppToolMeta() sdk.Meta {
	return sdk.Meta{
		"ui": map[string]any{
			"resourceUri": explorerAppURI,
			"visibility":  []string{"model", "app"},
		},
	}
}

func mcpAppVisibleToolMeta() sdk.Meta {
	return sdk.Meta{
		"ui": map[string]any{
			"visibility": []string{"model", "app"},
		},
	}
}

func mcpAppOnlyToolMeta() sdk.Meta {
	return sdk.Meta{
		"ui": map[string]any{
			"visibility": []string{"app"},
		},
	}
}

func mcpAppResourceMeta() sdk.Meta {
	return sdk.Meta{
		"ui": map[string]any{
			"prefersBorder": true,
			"csp": map[string]any{
				"resourceDomains": []string{},
				"connectDomains":  []string{},
				"frameDomains":    []string{},
			},
		},
	}
}

func (s *Server) registerMCPAppResources() {
	s.sdkServer.AddResource(&sdk.Resource{
		URI:         explorerAppURI,
		Name:        "OKF-Relate Knowledge Explorer",
		MIMEType:    mcpAppMIMEType,
		Description: "Interactive RelateDB-backed OKF concept graph explorer",
		Meta:        mcpAppResourceMeta(),
	}, func(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		html, err := ui.ExplorerHTML()
		if err != nil {
			return nil, err
		}
		return &sdk.ReadResourceResult{
			Contents: []*sdk.ResourceContents{{
				URI:      explorerAppURI,
				MIMEType: mcpAppMIMEType,
				Text:     html,
				Meta:     mcpAppResourceMeta(),
			}},
		}, nil
	})

	s.sdkServer.AddResource(&sdk.Resource{
		URI:         graphResourceURI,
		Name:        "OKF-Relate Graph JSON",
		MIMEType:    "application/json",
		Description: "Concept nodes, links, and facets queried from the RelateDB graph",
	}, func(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		s.mu.RLock()
		defer s.mu.RUnlock()

		conn, err := s.database.Connect()
		if err != nil {
			return nil, fmt.Errorf("connect to Relate graph: %w", err)
		}
		defer conn.Close()

		payload, err := buildGraphResourcePayload(conn, mcpBundleID)
		if err != nil {
			return nil, err
		}
		raw, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshal Relate graph resource: %w", err)
		}
		return &sdk.ReadResourceResult{
			Contents: []*sdk.ResourceContents{{
				URI:      graphResourceURI,
				MIMEType: "application/json",
				Text:     string(raw),
			}},
		}, nil
	})

	s.sdkServer.AddResource(&sdk.Resource{
		URI:         schemaResourceURI,
		Name:        "OKF-Relate Live Graph Schema",
		MIMEType:    "application/json",
		Description: "Live node-label and relationship summary generated from the RelateDB graph",
	}, func(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		s.mu.RLock()
		defer s.mu.RUnlock()

		conn, err := s.database.Connect()
		if err != nil {
			return nil, fmt.Errorf("connect to Relate graph: %w", err)
		}
		defer conn.Close()

		schema, err := buildLiveGraphSchema(conn, mcpBundleID)
		if err != nil {
			return nil, err
		}
		raw, err := json.Marshal(schema)
		if err != nil {
			return nil, fmt.Errorf("marshal live graph schema: %w", err)
		}
		return &sdk.ReadResourceResult{
			Contents: []*sdk.ResourceContents{{
				URI:      schemaResourceURI,
				MIMEType: "application/json",
				Text:     string(raw),
			}},
		}, nil
	})

	s.sdkServer.AddResource(&sdk.Resource{
		URI:         specResourceURI,
		Name:        "OKF-Relate Graph Specification",
		MIMEType:    "text/markdown",
		Description: "Canonical graph specification displayed in the explorer Help section",
	}, func(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		return &sdk.ReadResourceResult{
			Contents: []*sdk.ResourceContents{{
				URI:      specResourceURI,
				MIMEType: "text/markdown",
				Text:     embeddedDocs.GraphSpecMarkdown,
			}},
		}, nil
	})

	s.sdkServer.AddResource(&sdk.Resource{
		URI:         computationsURI,
		Name:        "OKF-Relate Attested Computations",
		MIMEType:    "text/markdown",
		Description: "Embedded attested computations and execution references displayed in the explorer Help section",
	}, func(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		markdown, err := embeddedDocs.GraphComputationsMarkdown()
		if err != nil {
			return nil, fmt.Errorf("build computations markdown: %w", err)
		}
		return &sdk.ReadResourceResult{
			Contents: []*sdk.ResourceContents{{
				URI:      computationsURI,
				MIMEType: "text/markdown",
				Text:     markdown,
			}},
		}, nil
	})
}

func buildLiveGraphSchema(conn *relate.Connection, bundleID string) (liveGraphSchema, error) {
	bundleCount, err := queryGraphCount(conn, `
		MATCH (b:Bundle {bundleId: $bundleId})
		RETURN count(b)
	`, bundleID)
	if err != nil {
		return liveGraphSchema{}, fmt.Errorf("count Bundle nodes: %w", err)
	}
	conceptCount, err := queryGraphCount(conn, `
		MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept)
		RETURN count(c)
	`, bundleID)
	if err != nil {
		return liveGraphSchema{}, fmt.Errorf("count Concept nodes: %w", err)
	}
	containsCount, err := queryGraphCount(conn, `
		MATCH (b:Bundle {bundleId: $bundleId})-[r:CONTAINS]->(c:Concept)
		RETURN count(r)
	`, bundleID)
	if err != nil {
		return liveGraphSchema{}, fmt.Errorf("count CONTAINS relationships: %w", err)
	}
	linksToCount, err := queryGraphCount(conn, `
		MATCH (source:Concept)-[r:LINKS_TO]->(target:Concept)
		WHERE source.bundleId = $bundleId AND target.bundleId = $bundleId
		RETURN count(r)
	`, bundleID)
	if err != nil {
		return liveGraphSchema{}, fmt.Errorf("count LINKS_TO relationships: %w", err)
	}

	return liveGraphSchema{
		Nodes: []liveSchemaNode{
			{Label: "Bundle", Count: bundleCount},
			{Label: "Concept", Count: conceptCount},
		},
		Relationships: []liveSchemaRelationship{
			{Type: "CONTAINS", From: "Bundle", To: "Concept", Count: containsCount},
			{Type: "LINKS_TO", From: "Concept", To: "Concept", Count: linksToCount},
		},
	}, nil
}

func queryGraphCount(conn *relate.Connection, query, bundleID string) (int64, error) {
	result, err := conn.QueryParams(query, map[string]any{"bundleId": bundleID})
	if err != nil {
		return 0, err
	}
	if len(result.Rows) != 1 || len(result.Rows[0]) != 1 {
		return 0, fmt.Errorf("count query returned %d rows; want exactly one row and one column", len(result.Rows))
	}
	count, ok := result.Rows[0][0].(int64)
	if !ok {
		return 0, fmt.Errorf("count query returned %T; want int64", result.Rows[0][0])
	}
	return count, nil
}

func buildGraphResourcePayload(conn *relate.Connection, bundleID string) (graphResourcePayload, error) {
	storedBundle, found, err := queryStoredBundle(conn, bundleID)
	if err != nil {
		return graphResourcePayload{}, err
	}
	if !found {
		return graphResourcePayload{}, fmt.Errorf("bundle %q not found", bundleID)
	}
	concepts, err := queryStoredConcepts(conn, bundleID, "")
	if err != nil {
		return graphResourcePayload{}, err
	}
	links, err := queryStoredGraphLinks(conn, bundleID)
	if err != nil {
		return graphResourcePayload{}, err
	}

	payload := graphResourcePayload{
		Title:       storedBundle.Title,
		Description: storedBundle.Description,
		OKFVersion:  storedBundle.OKFVersion,
		License:     storedBundle.License,
		Nodes:       make([]graphResourceNode, 0, len(concepts)),
		Edges:       make([]graphResourceEdge, 0),
		Types:       make([]string, 0),
		Tags:        make([]string, 0),
	}
	typeSet := make(map[string]bool)
	tagSet := make(map[string]bool)
	included := make(map[string]bool, len(concepts))
	now := time.Now()
	for _, concept := range concepts {
		var frontmatter bundle.Frontmatter
		if err := yaml.Unmarshal([]byte(concept.FrontmatterYAML), &frontmatter); err != nil {
			return graphResourcePayload{}, fmt.Errorf("decode frontmatter for concept %q: %w", concept.ID, err)
		}
		source := &bundle.Concept{Frontmatter: frontmatter}
		runtime := frontmatter.Runtime
		if runtime == "" && frontmatter.Attestation != nil {
			runtime = frontmatter.Attestation.Executor
		}
		payload.Nodes = append(payload.Nodes, graphResourceNode{
			ID:           concept.ID,
			Type:         concept.Type,
			Title:        concept.Title,
			Description:  concept.Description,
			Tags:         concept.Tags,
			Status:       concept.Status,
			TrustTier:    concept.TrustTier,
			SupersededBy: concept.SupersededBy,
			Stale:        source.IsStale(now),
			StaleAfter:   frontmatter.StaleAfter,
			Runtime:      runtime,
		})
		included[concept.ID] = true
		if concept.Type != "" {
			typeSet[concept.Type] = true
		}
		for _, tag := range concept.Tags {
			if tag != "" {
				tagSet[tag] = true
			}
		}
	}
	for _, concept := range concepts {
		for _, targetID := range links[concept.ID] {
			if included[targetID] {
				payload.Edges = append(payload.Edges, graphResourceEdge{From: concept.ID, To: targetID})
			}
		}
	}
	for conceptType := range typeSet {
		payload.Types = append(payload.Types, conceptType)
	}
	for tag := range tagSet {
		payload.Tags = append(payload.Tags, tag)
	}
	sort.Strings(payload.Types)
	sort.Strings(payload.Tags)
	return payload, nil
}
