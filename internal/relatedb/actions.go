package relatedb

import (
	"context"
	"crypto/sha256"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	okfbundle "github.com/abcubed3/okf/pkg/bundle"
	"github.com/abcubed3/okf/pkg/parser"
	relate "github.com/relatedb/relate/clients/go"
	"gopkg.in/yaml.v3"
)

// Export takes an OKF knowledge bundle and exports it to a relatedb-compatible format (.rl).
// It creates a new relatedb graph file at the specified graphPath and populates it with the concepts and links from the bundle.
// The bundleId is used to uniquely identify the bundle within the relatedb graph.
func Export(bundlePath string, bundleId string, graphPath string) error {
	ctx := context.Background()
	bundle, err := parser.ParseBundle(ctx, bundlePath)
	if err != nil {
		return fmt.Errorf("parse bundle %q: %w", bundlePath, err)
	}

	if err := os.MkdirAll(filepath.Dir(graphPath), 0o755); err != nil {
		return fmt.Errorf("create graph directory: %w", err)
	}
	db, err := relate.Open(graphPath)
	if err != nil {
		return fmt.Errorf("open graph store %q: %w", graphPath, err)
	}
	defer db.Close()

	conn, err := db.Connect()
	if err != nil {
		return fmt.Errorf("connect to graph store: %w", err)
	}
	defer conn.Close()

	if err := createBundleGraph(conn, bundle, bundleId); err != nil {
		return fmt.Errorf("create graph for bundle %q: %w", bundleId, err)
	}
	fmt.Printf("Loaded %d concepts from %s into %s\n", len(bundle.Concepts), bundlePath, graphPath)
	return nil
}

func createBundleGraph(conn *relate.Connection, bundle *okfbundle.Bundle, bundleID string) error {
	_, err := conn.QueryParams(`
		MERGE (b:Bundle {bundleId: $bundleId})
		SET b.okfVersion = $okfVersion,
		    b.title = $title,
		    b.description = $description,
		    b.license = $license
	`, map[string]any{
		"bundleId":    bundleID,
		"okfVersion":  bundle.OKFVersion,
		"title":       bundle.Title,
		"description": bundle.Description,
		"license":     bundle.License,
	})
	if err != nil {
		return fmt.Errorf("upsert bundle node: %w", err)
	}

	conceptIDs := make([]string, 0, len(bundle.Concepts))
	for conceptID := range bundle.Concepts {
		conceptIDs = append(conceptIDs, conceptID)
	}
	sort.Strings(conceptIDs)
	for _, conceptID := range conceptIDs {
		concept := bundle.Concepts[conceptID]
		properties, err := conceptProperties(bundleID, concept)
		if err != nil {
			return fmt.Errorf("build properties for concept %q: %w", conceptID, err)
		}
		_, err = conn.QueryParams(`
			MERGE (c:Concept {conceptKey: $conceptKey})
			SET c = $properties
			WITH c
			MATCH (b:Bundle {bundleId: $bundleId})
			MERGE (b)-[:CONTAINS]->(c)
		`, map[string]any{
			"conceptKey": properties["conceptKey"],
			"properties": properties,
			"bundleId":   bundleID,
		})
		if err != nil {
			return fmt.Errorf("upsert concept %q: %w", conceptID, err)
		}
	}

	for _, sourceID := range conceptIDs {
		source := bundle.Concepts[sourceID]
		for _, link := range conceptLinks(source, bundle.Concepts) {
			_, err := conn.QueryParams(`
				MATCH (source:Concept {conceptKey: $sourceKey})
				MATCH (target:Concept {conceptKey: $targetKey})
				MERGE (source)-[r:LINKS_TO {fragment: $fragment}]->(target)
			`, map[string]any{
				"sourceKey": bundleID + ":" + sourceID,
				"targetKey": bundleID + ":" + link.targetID,
				"fragment":  link.fragment,
			})
			if err != nil {
				return fmt.Errorf("link concept %q to %q: %w", sourceID, link.targetID, err)
			}
		}
	}
	return nil
}

func conceptProperties(bundleID string, concept *okfbundle.Concept) (map[string]any, error) {
	frontmatter, err := yaml.Marshal(concept.Frontmatter)
	if err != nil {
		return nil, err
	}
	hash := sha256.Sum256(append(frontmatter, []byte(concept.Body)...))
	status := string(concept.Frontmatter.Status)
	if status == "" {
		status = string(okfbundle.ConceptLifecycleStable)
	}

	properties := map[string]any{
		"conceptKey":      bundleID + ":" + concept.ID,
		"bundleId":        bundleID,
		"conceptId":       concept.ID,
		"path":            concept.Path,
		"type":            concept.Frontmatter.Type,
		"title":           concept.Frontmatter.Title,
		"description":     concept.Frontmatter.Desc,
		"resource":        concept.Frontmatter.Resource,
		"tags":            concept.Frontmatter.Tags,
		"status":          status,
		"trustTier":       concept.TrustTier(),
		"staleAfter":      concept.Frontmatter.StaleAfter,
		"supersededBy":    concept.Frontmatter.SupersededBy,
		"runtime":         concept.Frontmatter.Runtime,
		"bodyMarkdown":    concept.Body,
		"frontmatterYaml": string(frontmatter),
		"contentHash":     fmt.Sprintf("%x", hash),
	}
	if concept.Frontmatter.Generated != nil {
		properties["generatedBy"] = concept.Frontmatter.Generated.By
		properties["generatedAt"] = concept.Frontmatter.Generated.At
	}
	if window := concept.Frontmatter.UsageWindow; window != nil {
		properties["usageWindowFrom"] = window.From
		properties["usageWindowTo"] = window.To
	}
	if executor := concept.Frontmatter.Executor; executor != nil {
		properties["executorReceipt"] = executor.Receipt
	}
	return properties, nil
}

type conceptLink struct {
	targetID string
	fragment string
}

func conceptLinks(concept *okfbundle.Concept, concepts map[string]*okfbundle.Concept) []conceptLink {
	var links []conceptLink
	for remaining := concept.Body; ; {
		start := strings.Index(remaining, "](")
		if start < 0 {
			break
		}
		remaining = remaining[start+2:]
		end := strings.IndexByte(remaining, ')')
		if end < 0 {
			break
		}
		rawTarget := strings.TrimSpace(remaining[:end])
		remaining = remaining[end+1:]
		if strings.HasPrefix(rawTarget, "<") && strings.HasSuffix(rawTarget, ">") {
			rawTarget = strings.TrimSuffix(strings.TrimPrefix(rawTarget, "<"), ">")
		}
		parsed, err := url.Parse(rawTarget)
		if err != nil || parsed.Scheme != "" || parsed.Host != "" {
			continue
		}

		targetPath := parsed.Path
		if targetPath == "" {
			targetPath = concept.Path
		} else if strings.HasPrefix(targetPath, "/") {
			targetPath = strings.TrimPrefix(targetPath, "/")
		} else {
			targetPath = path.Join(path.Dir(concept.Path), targetPath)
		}
		targetPath = path.Clean(targetPath)
		if targetPath == ".." || strings.HasPrefix(targetPath, "../") {
			continue
		}
		targetID := strings.TrimSuffix(targetPath, ".md")
		if _, ok := concepts[targetID]; ok {
			links = append(links, conceptLink{targetID: targetID, fragment: parsed.Fragment})
		}
	}
	return links
}
