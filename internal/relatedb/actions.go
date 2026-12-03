package relatedb

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/abcubed3/okf/pkg/assembly"
	okfbundle "github.com/abcubed3/okf/pkg/bundle"
	"github.com/abcubed3/okf/pkg/parser"
	relate "github.com/relatedb/relate/clients/go"
	"gopkg.in/yaml.v3"
)

const mcpBundleID = "mcp"
const fullTextSeedLimit = 10

const createConceptFullTextIndex = `
	CREATE FULLTEXT INDEX concept_search IF NOT EXISTS
	FOR (c:Concept) ON EACH [c.searchText]
`

type storedBundle struct {
	OKFVersion  string
	Title       string
	Description string
	License     string
}

type storedConcept struct {
	ID              string
	Path            string
	Type            string
	Title           string
	Description     string
	Tags            []string
	Status          string
	TrustTier       string
	SupersededBy    string
	FrontmatterYAML string
	BodyMarkdown    string
	CitationsJSON   string
	ResolvedQuery   string
}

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
		properties, err := conceptProperties(bundleID, bundle.Path, concept)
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
	if _, err := conn.Query(createConceptFullTextIndex); err != nil {
		return fmt.Errorf("create concept full-text index: %w", err)
	}
	return nil
}

func openBundleStore(bundle *okfbundle.Bundle, bundleID string) (*relate.Database, error) {
	db, err := relate.Open(":memory:")
	if err != nil {
		return nil, fmt.Errorf("open in-memory Relate store: %w", err)
	}

	validBundle := *bundle
	validBundle.Concepts = make(map[string]*okfbundle.Concept)
	for _, conceptID := range sortedValidConceptIDs(bundle) {
		validBundle.Concepts[conceptID] = bundle.Concepts[conceptID]
	}

	conn, err := db.Connect()
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("connect to in-memory Relate store: %w", err)
	}
	if err := createBundleGraph(conn, &validBundle, bundleID); err != nil {
		conn.Close()
		db.Close()
		return nil, fmt.Errorf("populate in-memory Relate store: %w", err)
	}
	conn.Close()
	return db, nil
}

func queryStoredConcepts(conn *relate.Connection, bundleID, conceptID string) ([]storedConcept, error) {
	query := `
		MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept)
	`
	params := map[string]any{"bundleId": bundleID}
	if conceptID != "" {
		query += `WHERE c.conceptId = $conceptId
		`
		params["conceptId"] = conceptID
	}
	query += `
		RETURN c.conceptId, c.path, c.type, c.title, c.description,
		       c.tags, c.status, c.trustTier, c.supersededBy,
		       c.frontmatterYaml, c.bodyMarkdown, c.citationsJson, c.resolvedQuery
		ORDER BY c.conceptId
	`

	result, err := conn.QueryParams(query, params)
	if err != nil {
		return nil, fmt.Errorf("query concepts from Relate graph: %w", err)
	}
	concepts := make([]storedConcept, 0, len(result.Rows))
	for rowIndex, row := range result.Rows {
		concept, err := decodeStoredConcept(row)
		if err != nil {
			return nil, fmt.Errorf("decode Relate concept row %d: %w", rowIndex, err)
		}
		concepts = append(concepts, concept)
	}
	return concepts, nil
}

func queryStoredBundle(conn *relate.Connection, bundleID string) (*storedBundle, bool, error) {
	result, err := conn.QueryParams(`
		MATCH (b:Bundle {bundleId: $bundleId})
		RETURN b.okfVersion, b.title, b.description, b.license
	`, map[string]any{"bundleId": bundleID})
	if err != nil {
		return nil, false, fmt.Errorf("query bundle from Relate graph: %w", err)
	}
	if len(result.Rows) == 0 {
		return nil, false, nil
	}
	if len(result.Rows[0]) != 4 {
		return nil, false, fmt.Errorf("decode Relate bundle row: got %d columns, want 4", len(result.Rows[0]))
	}
	bundle := &storedBundle{}
	fields := []*string{&bundle.OKFVersion, &bundle.Title, &bundle.Description, &bundle.License}
	names := []string{"okfVersion", "title", "description", "license"}
	for i, field := range fields {
		value, err := graphString(result.Rows[0][i], names[i])
		if err != nil {
			return nil, false, fmt.Errorf("decode Relate bundle row: %w", err)
		}
		*field = value
	}
	return bundle, true, nil
}

func decodeStoredConcept(row []any) (storedConcept, error) {
	if len(row) != 13 {
		return storedConcept{}, fmt.Errorf("got %d columns, want 13", len(row))
	}
	var concept storedConcept
	fields := []*string{
		&concept.ID,
		&concept.Path,
		&concept.Type,
		&concept.Title,
		&concept.Description,
	}
	names := []string{"conceptId", "path", "type", "title", "description"}
	for i, field := range fields {
		value, err := graphString(row[i], names[i])
		if err != nil {
			return storedConcept{}, err
		}
		*field = value
	}
	if concept.ID == "" {
		return storedConcept{}, fmt.Errorf("conceptId is empty")
	}

	var err error
	if concept.Tags, err = graphStringList(row[5], "tags"); err != nil {
		return storedConcept{}, err
	}
	fields = []*string{
		&concept.Status,
		&concept.TrustTier,
		&concept.SupersededBy,
		&concept.FrontmatterYAML,
		&concept.BodyMarkdown,
		&concept.CitationsJSON,
		&concept.ResolvedQuery,
	}
	names = []string{"status", "trustTier", "supersededBy", "frontmatterYaml", "bodyMarkdown", "citationsJson", "resolvedQuery"}
	for i, field := range fields {
		value, err := graphString(row[i+6], names[i])
		if err != nil {
			return storedConcept{}, err
		}
		*field = value
	}
	return concept, nil
}

func graphString(value any, field string) (string, error) {
	if value == nil {
		return "", nil
	}
	text, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("%s has unexpected type %T", field, value)
	}
	return text, nil
}

func graphStringList(value any, field string) ([]string, error) {
	if value == nil {
		return nil, nil
	}
	switch values := value.(type) {
	case []string:
		return values, nil
	case []any:
		result := make([]string, 0, len(values))
		for i, item := range values {
			text, ok := item.(string)
			if !ok {
				return nil, fmt.Errorf("%s item %d has unexpected type %T", field, i, item)
			}
			result = append(result, text)
		}
		return result, nil
	default:
		return nil, fmt.Errorf("%s has unexpected type %T", field, value)
	}
}

func storedConceptDocument(concept storedConcept) (*okfbundle.Concept, error) {
	var frontmatter okfbundle.Frontmatter
	if err := yaml.Unmarshal([]byte(concept.FrontmatterYAML), &frontmatter); err != nil {
		return nil, fmt.Errorf("decode frontmatter for concept %q: %w", concept.ID, err)
	}
	var citations []okfbundle.Citation
	if concept.CitationsJSON != "" {
		if err := json.Unmarshal([]byte(concept.CitationsJSON), &citations); err != nil {
			return nil, fmt.Errorf("decode citations for concept %q: %w", concept.ID, err)
		}
	}
	return &okfbundle.Concept{
		ID:          concept.ID,
		Path:        concept.Path,
		Frontmatter: frontmatter,
		Body:        concept.BodyMarkdown,
		Citations:   citations,
	}, nil
}

func listStoredConcepts(conn *relate.Connection, bundleID string, excludeDeprecated bool) ([]storedConcept, error) {
	concepts, err := queryStoredConcepts(conn, bundleID, "")
	if err != nil {
		return nil, err
	}
	if !excludeDeprecated {
		return concepts, nil
	}
	filtered := make([]storedConcept, 0, len(concepts))
	for _, concept := range concepts {
		if !strings.EqualFold(concept.Status, "deprecated") {
			filtered = append(filtered, concept)
		}
	}
	return filtered, nil
}

func searchStoredConcepts(conn *relate.Connection, bundleID, query, conceptType, tag string, excludeDeprecated bool) ([]storedConcept, error) {
	concepts, err := queryStoredConcepts(conn, bundleID, "")
	if err != nil {
		return nil, err
	}

	tokens := tokenize(query)
	conceptType = strings.ToLower(conceptType)
	tag = strings.ToLower(tag)
	results := make([]storedConcept, 0)
	for _, concept := range concepts {
		if excludeDeprecated && strings.EqualFold(concept.Status, "deprecated") {
			continue
		}
		if conceptType != "" && strings.ToLower(concept.Type) != conceptType {
			continue
		}
		if tag != "" && !containsFold(concept.Tags, tag) {
			continue
		}
		if !matchesStoredConceptQuery(concept, tokens) {
			continue
		}
		results = append(results, concept)
	}
	return results, nil
}

type storedConceptMatch struct {
	ID    string
	Score float64
	Terms []string
}

func searchStoredConceptMatches(conn *relate.Connection, bundleID, query string) ([]storedConceptMatch, error) {
	query = strings.TrimSpace(query)
	if query == "" {
		return nil, fmt.Errorf("full-text search query cannot be empty")
	}
	terms := fullTextQueryTerms(query)
	if len(terms) == 0 {
		return []storedConceptMatch{}, nil
	}
	countResult, err := conn.Query(`
		MATCH (c:Concept)
		RETURN count(c)
	`)
	if err != nil {
		return nil, fmt.Errorf("count concepts for full-text search: %w", err)
	}
	if len(countResult.Rows) != 1 || len(countResult.Rows[0]) != 1 {
		return nil, fmt.Errorf("decode concept count for full-text search: unexpected result shape")
	}
	termHitLimit, ok := countResult.Rows[0][0].(int64)
	if !ok {
		return nil, fmt.Errorf("decode concept count for full-text search: got %T, want int64", countResult.Rows[0][0])
	}
	if termHitLimit == 0 {
		return []storedConceptMatch{}, nil
	}
	searchQuery := fmt.Sprintf(`
		MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(c:Concept)
		WITH count(c) AS total
		UNWIND $terms AS term
		MATCH (n:Concept)
		SEARCH n IN (FULLTEXT INDEX concept_search FOR term LIMIT $termHitLimit) SCORE AS bm25
		WHERE n.bundleId = $bundleId
		WITH total, term, collect({n: n, bm25: bm25}) AS hits
		WITH total, term, log(toFloat(total) / size(hits)) AS idf, hits
		UNWIND hits AS h
		WITH h.n AS n, sum(idf) AS score, sum(h.bm25) AS bm25, collect(term) AS matched
		RETURN n.conceptId, score, bm25, matched
		ORDER BY score DESC, bm25 DESC, n.conceptId
		LIMIT %d
	`, fullTextSeedLimit)
	result, err := conn.QueryParams(searchQuery, map[string]any{
		"bundleId":     bundleID,
		"terms":        terms,
		"termHitLimit": termHitLimit,
	})
	if err != nil {
		return nil, fmt.Errorf("search concepts in Relate graph: %w", err)
	}
	matches := make([]storedConceptMatch, 0, len(result.Rows))
	for rowIndex, row := range result.Rows {
		if len(row) != 4 {
			return nil, fmt.Errorf("decode Relate search row %d: got %d columns, want 4", rowIndex, len(row))
		}
		id, err := graphString(row[0], "conceptId")
		if err != nil {
			return nil, fmt.Errorf("decode Relate search row %d: %w", rowIndex, err)
		}
		score, ok := row[1].(float64)
		if !ok {
			return nil, fmt.Errorf("decode Relate search row %d: score has unexpected type %T", rowIndex, row[1])
		}
		terms, err := graphStringList(row[3], "matched terms")
		if err != nil {
			return nil, fmt.Errorf("decode Relate search row %d: %w", rowIndex, err)
		}
		matches = append(matches, storedConceptMatch{ID: id, Score: score, Terms: terms})
	}
	return matches, nil
}

func fullTextQueryTerms(query string) []string {
	stopWords := map[string]struct{}{
		"a": {}, "an": {}, "and": {}, "are": {}, "as": {}, "at": {}, "be": {}, "by": {},
		"can": {}, "could": {}, "did": {}, "do": {}, "does": {}, "for": {}, "from": {},
		"has": {}, "have": {}, "how": {}, "i": {}, "in": {}, "is": {}, "it": {}, "me": {},
		"of": {}, "on": {}, "or": {}, "please": {}, "that": {}, "the": {}, "this": {},
		"to": {}, "was": {}, "were": {}, "what": {}, "when": {}, "where": {}, "which": {},
		"who": {}, "why": {}, "would": {}, "such": {},
	}
	tokens := tokenize(query)
	terms := make([]string, 0, len(tokens))
	seen := make(map[string]struct{}, len(tokens))
	for _, token := range tokens {
		if _, isStopWord := stopWords[token]; isStopWord {
			continue
		}
		if _, duplicate := seen[token]; duplicate {
			continue
		}
		seen[token] = struct{}{}
		terms = append(terms, token)
	}
	return terms
}

func containsFold(values []string, target string) bool {
	for _, value := range values {
		if strings.EqualFold(value, target) {
			return true
		}
	}
	return false
}

func matchesStoredConceptQuery(concept storedConcept, tokens []string) bool {
	if len(tokens) == 0 {
		return true
	}
	searchText := strings.ToLower(strings.Join([]string{
		concept.ID,
		concept.Title,
		concept.Description,
		concept.BodyMarkdown,
		strings.Join(concept.Tags, " "),
	}, " "))
	for _, token := range tokens {
		if !strings.Contains(searchText, token) {
			return false
		}
	}
	return true
}

func getStoredConcept(conn *relate.Connection, bundleID, conceptID string) (*storedConcept, bool, error) {
	concepts, err := queryStoredConcepts(conn, bundleID, conceptID)
	if err != nil {
		return nil, false, err
	}
	if len(concepts) == 0 {
		return nil, false, nil
	}
	return &concepts[0], true, nil
}

func loadStoredAssemblyGraph(conn *relate.Connection, bundleID string) (*assembly.ConceptGraph, error) {
	concepts, err := queryStoredConcepts(conn, bundleID, "")
	if err != nil {
		return nil, err
	}
	graph := &assembly.ConceptGraph{Nodes: make(map[string]*assembly.ConceptNode, len(concepts))}
	for _, concept := range concepts {
		var frontmatter okfbundle.Frontmatter
		if err := yaml.Unmarshal([]byte(concept.FrontmatterYAML), &frontmatter); err != nil {
			return nil, fmt.Errorf("decode frontmatter for concept %q: %w", concept.ID, err)
		}
		graph.Nodes[concept.ID] = &assembly.ConceptNode{
			Concept: &okfbundle.Concept{
				ID:          concept.ID,
				Path:        concept.Path,
				Frontmatter: frontmatter,
				Body:        concept.BodyMarkdown,
			},
			OutLinks: []string{},
			InLinks:  []string{},
		}
	}

	links, err := queryStoredGraphLinks(conn, bundleID)
	if err != nil {
		return nil, err
	}
	for sourceID, targetIDs := range links {
		source, exists := graph.Nodes[sourceID]
		if !exists {
			return nil, fmt.Errorf("Relate link source %q is not in bundle %q", sourceID, bundleID)
		}
		for _, targetID := range targetIDs {
			target, exists := graph.Nodes[targetID]
			if !exists {
				continue
			}
			source.OutLinks = append(source.OutLinks, targetID)
			target.InLinks = append(target.InLinks, sourceID)
		}
	}
	for _, node := range graph.Nodes {
		sort.Strings(node.OutLinks)
		sort.Strings(node.InLinks)
	}
	return graph, nil
}

func queryStoredGraphLinks(conn *relate.Connection, bundleID string) (map[string][]string, error) {
	result, err := conn.QueryParams(`
		MATCH (b:Bundle {bundleId: $bundleId})-[:CONTAINS]->(source:Concept)
		OPTIONAL MATCH (source)-[:LINKS_TO]->(target:Concept)
		RETURN source.conceptId, collect(DISTINCT target.conceptId)
		ORDER BY source.conceptId
	`, map[string]any{"bundleId": bundleID})
	if err != nil {
		return nil, fmt.Errorf("query Relate graph links: %w", err)
	}
	links := make(map[string][]string, len(result.Rows))
	for rowIndex, row := range result.Rows {
		if len(row) != 2 {
			return nil, fmt.Errorf("decode Relate link row %d: got %d columns, want 2", rowIndex, len(row))
		}
		sourceID, err := graphString(row[0], "source conceptId")
		if err != nil {
			return nil, fmt.Errorf("decode Relate link row %d: %w", rowIndex, err)
		}
		targetIDs, err := graphStringList(row[1], "target conceptIds")
		if err != nil {
			return nil, fmt.Errorf("decode Relate link row %d: %w", rowIndex, err)
		}
		sort.Strings(targetIDs)
		links[sourceID] = targetIDs
	}
	return links, nil
}

func conceptProperties(bundleID, bundleRoot string, concept *okfbundle.Concept) (map[string]any, error) {
	frontmatter, err := yaml.Marshal(concept.Frontmatter)
	if err != nil {
		return nil, err
	}
	citations, err := json.Marshal(concept.Citations)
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
		"citationsJson":   string(citations),
		"resolvedQuery":   concept.ResolvedQuery(bundleRoot),
		"searchText": strings.Join([]string{
			concept.ID,
			concept.Frontmatter.Title,
			concept.Frontmatter.Desc,
			strings.Join(concept.Frontmatter.Tags, " "),
			concept.Body,
		}, " "),
		"contentHash": fmt.Sprintf("%x", hash),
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
		if link, ok := resolveConceptLink(rawTarget, concept.Path, concepts); ok {
			links = append(links, link)
		}
	}

	references := []string{concept.Frontmatter.Computation}
	if executor := concept.Frontmatter.Executor; executor != nil {
		references = append(references, executor.Resource)
	}
	if attester := concept.Frontmatter.Attester; attester != nil {
		references = append(references, attester.Resource)
	}
	for _, source := range concept.Frontmatter.Sources {
		references = append(references, source.Resource)
	}
	for _, reference := range references {
		if link, ok := resolveConceptLink(reference, concept.Path, concepts); ok {
			links = append(links, link)
		}
	}
	return links
}

func resolveConceptLink(rawTarget, sourcePath string, concepts map[string]*okfbundle.Concept) (conceptLink, bool) {
	rawTarget = strings.TrimSpace(rawTarget)
	if rawTarget == "" {
		return conceptLink{}, false
	}
	if strings.HasPrefix(rawTarget, "<") && strings.HasSuffix(rawTarget, ">") {
		rawTarget = strings.TrimSuffix(strings.TrimPrefix(rawTarget, "<"), ">")
	}
	parsed, err := url.Parse(rawTarget)
	if err != nil || parsed.Scheme != "" || parsed.Host != "" {
		return conceptLink{}, false
	}

	targetPath := parsed.Path
	if targetPath == "" {
		targetPath = sourcePath
	} else if strings.HasPrefix(targetPath, "/") {
		targetPath = strings.TrimPrefix(targetPath, "/")
	} else {
		targetPath = path.Join(path.Dir(sourcePath), targetPath)
	}
	targetPath = path.Clean(targetPath)
	if targetPath == ".." || strings.HasPrefix(targetPath, "../") {
		return conceptLink{}, false
	}
	targetID := strings.TrimSuffix(targetPath, ".md")
	if _, ok := concepts[targetID]; !ok {
		return conceptLink{}, false
	}
	return conceptLink{targetID: targetID, fragment: parsed.Fragment}, true
}
