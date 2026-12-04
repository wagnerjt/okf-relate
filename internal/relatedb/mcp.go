// Package relatedb implements a Model Context Protocol (MCP) server for OKF.
// It exposes resources, prompts, and tools to search and assemble context from the concept graph.
package relatedb

import (
	"context"
	"crypto/subtle"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/abcubed3/okf/pkg/assembly"
	"github.com/abcubed3/okf/pkg/bundle"
	"github.com/abcubed3/okf/pkg/parser"
	"github.com/fsnotify/fsnotify"
	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	relate "github.com/relatedb/relate/clients/go"
	"gopkg.in/yaml.v3"
)

// Server uses an inmemory RelateDB graph to implement the MCP server functionality.
type Server struct {
	// bundlePath is the absolute path to the bundle directory.
	bundlePath string
	// sdkServer is the underlying Model Context Protocol SDK server instance.
	sdkServer *sdk.Server
	// Token is an optional authentication token for HTTP transport.
	Token string

	mu sync.RWMutex
	// database stores the graph used by MCP query tools.
	database *relate.Database
	ready    bool
}

// NewMCPServer parses the OKF bundle and initializes the MCP Server.
func NewMCPServer(bundlePath string) (*Server, error) {
	absPath, err := filepath.Abs(bundlePath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve absolute path of bundle: %w", err)
	}

	b, err := parser.ParseBundle(context.Background(), absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to parse OKF bundle: %w", err)
	}
	db, err := openBundleStore(b, mcpBundleID)
	if err != nil {
		return nil, err
	}

	caps := &sdk.ServerCapabilities{}
	caps.AddExtension(mcpAppExtensionID, map[string]any{
		"mimeTypes": []string{mcpAppMIMEType},
	})

	sdkServer := sdk.NewServer(
		&sdk.Implementation{
			Name:    "okf-relate",
			Version: "1.0.0",
		},
		&sdk.ServerOptions{
			Capabilities: caps,
		},
	)

	s := &Server{
		bundlePath: absPath,
		sdkServer:  sdkServer,
		database:   db,
		ready:      true,
	}

	s.registerCapabilities()

	return s, nil
}

// registerCapabilities registers resources, tools, and prompts with the MCP Server.
func (s *Server) registerCapabilities() {
	// 1. Resources: okf://index
	s.sdkServer.AddResource(&sdk.Resource{
		URI:         "okf://index",
		Name:        "OKF Bundle Index",
		MIMEType:    "text/markdown",
		Description: "List of all concepts in the OKF bundle",
	}, func(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		s.mu.RLock()
		defer s.mu.RUnlock()

		conn, err := s.database.Connect()
		if err != nil {
			return nil, fmt.Errorf("connect to Relate graph: %w", err)
		}
		defer conn.Close()

		graphBundle, found, err := queryStoredBundle(conn, mcpBundleID)
		if err != nil {
			return nil, err
		}
		if !found {
			return nil, fmt.Errorf("bundle %q not found", mcpBundleID)
		}
		concepts, err := listStoredConcepts(conn, mcpBundleID, false)
		if err != nil {
			return nil, err
		}

		var indexBuilder strings.Builder
		bundleTitle := graphBundle.Title
		if bundleTitle == "" {
			bundleTitle = "OKF Bundle Index"
		}
		_, _ = fmt.Fprintf(&indexBuilder, "# %s\n\n", bundleTitle)
		if bundleTitle != "OKF Bundle Index" {
			indexBuilder.WriteString("<!-- OKF Bundle Index -->\n")
		}
		if graphBundle.Description != "" {
			indexBuilder.WriteString(graphBundle.Description)
			indexBuilder.WriteString("\n\n")
		}
		if graphBundle.OKFVersion != "" || graphBundle.License != "" {
			ver := graphBundle.OKFVersion
			if ver == "" {
				ver = "0.3"
			}
			_, _ = fmt.Fprintf(&indexBuilder, "- **OKF Version:** `%s`\n", ver)
			if graphBundle.License != "" {
				_, _ = fmt.Fprintf(&indexBuilder, "- **License:** `%s`\n", graphBundle.License)
			}
			indexBuilder.WriteString("\n")
		}
		for _, concept := range concepts {
			_, _ = fmt.Fprintf(&indexBuilder, "- [%s](okf://concept/%s) (%s): %s\n", concept.Title, concept.ID, concept.Type, concept.Description)
		}
		return &sdk.ReadResourceResult{
			Contents: []*sdk.ResourceContents{
				{
					URI:      "okf://index",
					MIMEType: "text/markdown",
					Text:     indexBuilder.String(),
				},
			},
		}, nil
	})

	// 2. Resource Template: okf://concept/{id}
	s.sdkServer.AddResourceTemplate(&sdk.ResourceTemplate{
		URITemplate: "okf://concept/{+id}",
		Name:        "OKF Concept Document",
		MIMEType:    "text/markdown",
		Description: "Raw OKF concept document including frontmatter and body",
	}, func(ctx context.Context, req *sdk.ReadResourceRequest) (*sdk.ReadResourceResult, error) {
		s.mu.RLock()
		defer s.mu.RUnlock()

		uri := req.Params.URI
		id := strings.TrimPrefix(uri, "okf://concept/")
		conn, err := s.database.Connect()
		if err != nil {
			return nil, fmt.Errorf("connect to Relate graph: %w", err)
		}
		defer conn.Close()
		concept, exists, err := getStoredConcept(conn, mcpBundleID, id)
		if err != nil {
			return nil, err
		}
		if !exists {
			return nil, fmt.Errorf("concept %q not found", id)
		}
		document, err := storedConceptDocument(*concept)
		if err != nil {
			return nil, err
		}
		content := formatRawConcept(document)
		return &sdk.ReadResourceResult{
			Contents: []*sdk.ResourceContents{
				{
					URI:      uri,
					MIMEType: "text/markdown",
					Text:     content,
				},
			},
		}, nil
	})

	s.registerMCPAppResources()

	// 4. Tools
	commonToolAnnotation := &sdk.ToolAnnotations{
		DestructiveHint: new(false),
		IdempotentHint:  true,
		OpenWorldHint:   new(false),
		ReadOnlyHint:    true,
	}

	sdk.AddTool(s.sdkServer, &sdk.Tool{
		Name:        "list_concepts",
		Description: "List all concepts in the OKF bundle with their types and descriptions.",
		Annotations: commonToolAnnotation,
		Meta:        mcpAppToolMeta(),
	}, s.handleListConcepts)

	sdk.AddTool(s.sdkServer, &sdk.Tool{
		Name:        "search_concepts",
		Description: "Search concepts in the OKF bundle by query (matching ID, title, description, or tags) or filter by type or tag.",
		Annotations: commonToolAnnotation,
		Meta:        mcpAppToolMeta(),
	}, s.handleSearchConcepts)

	sdk.AddTool(s.sdkServer, &sdk.Tool{
		Name:        "get_concept",
		Description: "Retrieve a specific OKF concept document by its unique ID (e.g. tables/users).",
		Annotations: commonToolAnnotation,
		Meta:        mcpAppVisibleToolMeta(),
	}, s.handleGetConcept)

	sdk.AddTool(s.sdkServer, &sdk.Tool{
		Name:        "assemble_context",
		Description: "Build a pruned, cohesive context subset of the concept graph starting from a concept ID, traversing related links.",
		Annotations: commonToolAnnotation,
	}, s.handleAssembleContext)

	sdk.AddTool(s.sdkServer, &sdk.Tool{
		Name:        "ask_knowledge_base",
		Description: "Find matching concepts with Relate full-text search and return their graph context without generating an answer.",
		Annotations: commonToolAnnotation,
	}, s.handleAskKnowledgeBase)

	sdk.AddTool(s.sdkServer, &sdk.Tool{
		Name:        "list_attested_computations",
		Description: "List embedded Attested Computation payloads, optionally filtered by a case-insensitive name, ID, or title substring. Available only to the MCP App.",
		Annotations: commonToolAnnotation,
		Meta:        mcpAppOnlyToolMeta(),
	}, s.handleListAttestedComputations)

	sdk.AddTool(s.sdkServer, &sdk.Tool{
		Name:        "run_attested_computation",
		Description: "Run an embedded Attested Computation by exact ID or title. Supply every required declared parameter; bundleId is bound to the loaded bundle. Accepts no caller-provided Cypher and is available only to the MCP App.",
		Annotations: commonToolAnnotation,
		Meta:        mcpAppOnlyToolMeta(),
	}, s.handleRunAttestedComputation)
}

func isAllowedLocalOrigin(origin string) bool {
	u, err := url.Parse(origin)
	if err != nil {
		return false
	}
	if (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return host == "localhost" || host == "127.0.0.1" || host == "::1"
}

// StartHTTP starts the server using HTTP transport (HTTP/streaming endpoint).
func (s *Server) StartHTTP(addr string) error {
	defer s.Close()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	if err := s.StartWatcher(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: Failed to start file watcher: %v\n", err)
	}

	server := &http.Server{
		Addr:    addr,
		Handler: s.httpHandler(),
	}

	return server.ListenAndServe()
}

func (s *Server) httpHandler() http.Handler {
	handler := sdk.NewStreamableHTTPHandler(func(req *http.Request) *sdk.Server {
		return s.sdkServer
	}, nil)

	// Secure HTTP Handler with CORS boundaries and Bearer Token authentication
	secureHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// 1. CORS check
		origin := r.Header.Get("Origin")
		if origin != "" {
			// Restrict origin to localhost / local IP addresses
			if isAllowedLocalOrigin(origin) {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				w.Header().Set("Access-Control-Allow-Credentials", "true")
				w.Header().Set("Access-Control-Expose-Headers", "Mcp-Session-Id")
				w.Header().Add("Vary", "Origin")
			} else {
				http.Error(w, "Forbidden origin", http.StatusForbidden)
				return
			}
		}

		if r.Method == "OPTIONS" {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Mcp-Session-Id, MCP-Protocol-Version")
			w.WriteHeader(http.StatusOK)
			return
		}

		// 2. Token authentication validation
		if s.Token != "" {
			reqToken := r.URL.Query().Get("token")
			if reqToken == "" {
				authHeader := r.Header.Get("Authorization")
				if strings.HasPrefix(authHeader, "Bearer ") {
					reqToken = strings.TrimPrefix(authHeader, "Bearer ")
				}
			}

			if subtle.ConstantTimeCompare([]byte(reqToken), []byte(s.Token)) != 1 {
				http.Error(w, "Unauthorized: invalid or missing token", http.StatusUnauthorized)
				return
			}
		}

		handler.ServeHTTP(w, r)
	})

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	mux.HandleFunc("GET /ready", func(w http.ResponseWriter, r *http.Request) {
		s.mu.RLock()
		ready := s.ready && s.database != nil
		s.mu.RUnlock()
		if !ready {
			http.Error(w, "not ready", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	mux.Handle("/", secureHandler)

	return mux
}

func (s *Server) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.database != nil {
		s.database.Close()
		s.database = nil
	}
	s.ready = false
}

// StartWatcher sets up fsnotify to monitor bundle updates in the background.
func (s *Server) StartWatcher(ctx context.Context) error {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}

	err = filepath.Walk(s.bundlePath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if strings.HasPrefix(info.Name(), ".") && info.Name() != "." {
				return filepath.SkipDir
			}
			return watcher.Add(path)
		}
		return nil
	})
	if err != nil {
		_ = watcher.Close()
		return err
	}

	go func() {
		defer func() { _ = watcher.Close() }()
		for {
			select {
			case <-ctx.Done():
				return
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				if filepath.Ext(event.Name) == ".md" {
					if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) || event.Has(fsnotify.Remove) {
						s.reloadBundle()
					}
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				fmt.Fprintf(os.Stderr, "Watcher error: %v\n", err)
			}
		}
	}()

	return nil
}

// reloadBundle parses the bundle root directory again to load modifications.
func (s *Server) reloadBundle() {
	s.mu.Lock()
	defer s.mu.Unlock()

	b, err := parser.ParseBundle(context.Background(), s.bundlePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to reload bundle: %v\n", err)
		return
	}
	db, err := openBundleStore(b, mcpBundleID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to rebuild Relate graph: %v\n", err)
		return
	}
	oldDB := s.database
	s.database = db
	s.ready = true
	if oldDB != nil {
		oldDB.Close()
	}
	fmt.Fprintln(os.Stderr, "Successfully reloaded OKF bundle in memory!")
}

// tokenize splits a text string into lowercase alphanumeric words.
func tokenize(text string) []string {
	lower := strings.ToLower(text)
	var tokens []string
	var current strings.Builder
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			current.WriteRune(r)
		} else {
			if current.Len() > 0 {
				tokens = append(tokens, current.String())
				current.Reset()
			}
		}
	}
	if current.Len() > 0 {
		tokens = append(tokens, current.String())
	}
	return tokens
}

// formatRawConcept formats the raw concept markdown representation (re-marshaled YAML frontmatter + body).
func formatRawConcept(c *bundle.Concept) string {
	fmBytes, err := yaml.Marshal(c.Frontmatter)
	if err != nil {
		return c.Body
	}
	return fmt.Sprintf("---\n%s---\n%s", string(fmBytes), c.Body)
}

// --- Tool Handlers ---

// ListConceptsArgs represents arguments for the list_concepts tool.
type ListConceptsArgs struct {
	ExcludeDeprecated *bool `json:"exclude_deprecated,omitempty" jsonschema:"optional flag to omit deprecated concepts"`
}

// ConceptSummary provides a concise overview of a concept.
type ConceptSummary struct {
	ID           string   `json:"id"`
	Type         string   `json:"type"`
	Title        string   `json:"title"`
	Description  string   `json:"description"`
	Tags         []string `json:"tags,omitempty"`
	Status       string   `json:"status,omitempty"`
	TrustTier    string   `json:"trust_tier,omitempty"`
	SupersededBy string   `json:"superseded_by,omitempty"`
}

// ListConceptsResult encapsulates the search response containing lists of concepts.
type ListConceptsResult struct {
	Concepts []ConceptSummary `json:"concepts"`
}

func sortedValidConceptIDs(b *bundle.Bundle) []string {
	if b == nil {
		return nil
	}
	ids := make([]string, 0, len(b.Concepts))
	for id, c := range b.Concepts {
		if c == nil || c.ParseError != "" {
			continue
		}
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}

// handleListConcepts returns a summary list of all available concepts in the bundle.
func (s *Server) handleListConcepts(ctx context.Context, req *sdk.CallToolRequest, args ListConceptsArgs) (*sdk.CallToolResult, ListConceptsResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	excludeDep := args.ExcludeDeprecated != nil && *args.ExcludeDeprecated
	conn, err := s.database.Connect()
	if err != nil {
		return nil, ListConceptsResult{}, fmt.Errorf("connect to Relate graph: %w", err)
	}
	defer conn.Close()

	concepts, err := listStoredConcepts(conn, mcpBundleID, excludeDep)
	if err != nil {
		return nil, ListConceptsResult{}, err
	}
	list := make([]ConceptSummary, 0, len(concepts))
	for _, concept := range concepts {
		list = append(list, summarizeStoredConcept(concept))
	}
	return &sdk.CallToolResult{
		Content: []sdk.Content{
			&sdk.TextContent{
				Text: fmt.Sprintf("Found %d concepts in the bundle.", len(list)),
			},
		},
	}, ListConceptsResult{Concepts: list}, nil
}

// SearchConceptsArgs defines search criteria for searching/filtering concepts.
type SearchConceptsArgs struct {
	Query             string `json:"query,omitempty" jsonschema:"optional keyword query to match against ID, title, description, or tags"`
	Type              string `json:"type,omitempty" jsonschema:"optional concept type to filter by (e.g. BigQuery Table)"`
	Tag               string `json:"tag,omitempty" jsonschema:"optional tag to filter by"`
	ExcludeDeprecated *bool  `json:"exclude_deprecated,omitempty" jsonschema:"optional flag to omit deprecated concepts"`
}

// SearchConceptsResult encapsulates the search outcomes.
type SearchConceptsResult struct {
	Concepts []ConceptSummary `json:"concepts"`
}

// handleSearchConcepts executes searching and filtering based on the provided SearchConceptsArgs.
func (s *Server) handleSearchConcepts(ctx context.Context, req *sdk.CallToolRequest, args SearchConceptsArgs) (*sdk.CallToolResult, SearchConceptsResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	conn, err := s.database.Connect()
	if err != nil {
		return nil, SearchConceptsResult{}, fmt.Errorf("connect to Relate graph: %w", err)
	}
	defer conn.Close()

	excludeDep := args.ExcludeDeprecated != nil && *args.ExcludeDeprecated
	concepts, err := searchStoredConcepts(conn, mcpBundleID, args.Query, args.Type, args.Tag, excludeDep)
	if err != nil {
		return nil, SearchConceptsResult{}, err
	}
	results := make([]ConceptSummary, 0, len(concepts))
	for _, concept := range concepts {
		results = append(results, summarizeStoredConcept(concept))
	}

	return &sdk.CallToolResult{
		Content: []sdk.Content{
			&sdk.TextContent{
				Text: fmt.Sprintf("Found %d search results.", len(results)),
			},
		},
	}, SearchConceptsResult{Concepts: results}, nil
}

func summarizeStoredConcept(concept storedConcept) ConceptSummary {
	return ConceptSummary{
		ID:           concept.ID,
		Type:         concept.Type,
		Title:        concept.Title,
		Description:  concept.Description,
		Tags:         concept.Tags,
		Status:       concept.Status,
		TrustTier:    concept.TrustTier,
		SupersededBy: concept.SupersededBy,
	}
}

// GetConceptArgs represents the target concept ID parameter.
type GetConceptArgs struct {
	ID string `json:"id" jsonschema:"the unique ID of the concept (e.g. tables/users)"`
}

// GetConceptResult provides the full content of a requested concept.
type GetConceptResult struct {
	ID            string            `json:"id"`
	Path          string            `json:"path"`
	Frontmatter   interface{}       `json:"frontmatter"`
	Body          string            `json:"body"`
	TrustTier     string            `json:"trust_tier,omitempty"`
	ResolvedQuery string            `json:"resolved_query,omitempty"`
	Citations     []bundle.Citation `json:"citations,omitempty"`
}

// handleGetConcept retrieves a specific OKF concept document by its unique ID.
func (s *Server) handleGetConcept(ctx context.Context, req *sdk.CallToolRequest, args GetConceptArgs) (*sdk.CallToolResult, GetConceptResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	conn, err := s.database.Connect()
	if err != nil {
		return nil, GetConceptResult{}, fmt.Errorf("connect to Relate graph: %w", err)
	}
	defer conn.Close()

	record, exists, err := getStoredConcept(conn, mcpBundleID, args.ID)
	if err != nil {
		return nil, GetConceptResult{}, err
	}
	if !exists {
		return nil, GetConceptResult{}, fmt.Errorf("concept %q not found", args.ID)
	}

	document, err := storedConceptDocument(*record)
	if err != nil {
		return nil, GetConceptResult{}, err
	}
	rawContent := formatRawConcept(document)
	return &sdk.CallToolResult{
		Content: []sdk.Content{
			&sdk.TextContent{
				Text: rawContent,
			},
		},
	}, GetConceptResult{
		ID:            record.ID,
		Path:          record.Path,
		Frontmatter:   document.Frontmatter,
		Body:          record.BodyMarkdown,
		TrustTier:     record.TrustTier,
		ResolvedQuery: record.ResolvedQuery,
		Citations:     document.Citations,
	}, nil
}

// AssembleContextArgs represents the parameters configuring relationship graph context building.
type AssembleContextArgs struct {
	ID        string  `json:"id" jsonschema:"the unique starting ID of the concept"`
	Depth     *int    `json:"depth,omitempty" jsonschema:"optional maximum depth of links to traverse (default 2)"`
	Direction *string `json:"direction,omitempty" jsonschema:"optional direction of links to follow: outbound, inbound, bidirectional (default bidirectional)"`
	MaxChars  *int    `json:"max_chars,omitempty" jsonschema:"optional maximum character budget (default 16000)"`
	Format    *string `json:"format,omitempty" jsonschema:"optional format of assembled context: xml or markdown (default xml)"`
}

// AssembleContextResult contains the output text of the assembled context.
type AssembleContextResult struct {
	Context         string              `json:"context"`
	TotalTokens     int                 `json:"totalTokens"`
	TotalCharacters int                 `json:"totalCharacters"`
	Nodes           []assembly.NodeStat `json:"nodes"`
}

const (
	maxServerDepth = 10
	maxServerChars = 200000
)

// handleAssembleContext builds a pruned, cohesive context subset starting from a concept ID.
func (s *Server) handleAssembleContext(ctx context.Context, req *sdk.CallToolRequest, args AssembleContextArgs) (*sdk.CallToolResult, AssembleContextResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	opts := assembly.DefaultOptions()

	if args.Depth != nil {
		d := *args.Depth
		if d < 0 {
			d = 0
		} else if d > maxServerDepth {
			d = maxServerDepth
		}
		opts.MaxDepth = d
	}
	if args.Direction != nil {
		opts.Direction = assembly.Direction(*args.Direction)
	}
	if args.MaxChars != nil {
		mc := *args.MaxChars
		if mc < 1 {
			mc = 1
		} else if mc > maxServerChars {
			mc = maxServerChars
		}
		opts.MaxCharacters = mc
		opts.MaxTokens = mc / 4
	}
	if args.Format != nil {
		opts.Format = *args.Format
	}

	conn, err := s.database.Connect()
	if err != nil {
		return nil, AssembleContextResult{}, fmt.Errorf("connect to Relate graph: %w", err)
	}
	defer conn.Close()

	graph, err := loadStoredAssemblyGraph(conn, mcpBundleID)
	if err != nil {
		return nil, AssembleContextResult{}, err
	}
	res, err := assembly.AssembleContext(graph, args.ID, opts)
	if err != nil {
		return nil, AssembleContextResult{}, err
	}

	nodes := res.Nodes
	if nodes == nil {
		nodes = []assembly.NodeStat{}
	}

	return &sdk.CallToolResult{
		Content: []sdk.Content{
			&sdk.TextContent{
				Text: res.Context,
			},
		},
	}, AssembleContextResult{
		Context:         res.Context,
		TotalTokens:     res.TotalTokens,
		TotalCharacters: res.TotalCharacters,
		Nodes:           nodes,
	}, nil
}

// AskKnowledgeBaseArgs defines parameters for searching the knowledge graph.
type AskKnowledgeBaseArgs struct {
	Query       string  `json:"query" jsonschema:"the natural language question to ask"`
	SeedConcept *string `json:"seed_concept,omitempty" jsonschema:"optional seed concept ID"`
	Depth       *int    `json:"depth,omitempty" jsonschema:"optional traversal depth (default 2)"`
}

// AskKnowledgeBaseResult contains full-text matches and graph-assembled context.
type AskKnowledgeBaseResult struct {
	Query              string   `json:"query"`
	Context            string   `json:"context"`
	SeedConcept        string   `json:"seedConcept,omitempty"`
	MatchedConcepts    []string `json:"matchedConcepts"`
	ReferencedConcepts []string `json:"referencedConcepts"`
	Attestations       []string `json:"attestations"`
}

const maxAskContextCharacters = 16000

// handleAskKnowledgeBase searches the Relate graph and returns matching graph context.
func (s *Server) handleAskKnowledgeBase(ctx context.Context, req *sdk.CallToolRequest, args AskKnowledgeBaseArgs) (*sdk.CallToolResult, AskKnowledgeBaseResult, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	args.Query = strings.TrimSpace(args.Query)
	conn, err := s.database.Connect()
	if err != nil {
		return nil, AskKnowledgeBaseResult{}, fmt.Errorf("connect to Relate graph: %w", err)
	}
	defer conn.Close()

	matches, err := searchStoredConceptMatches(conn, mcpBundleID, args.Query)
	if err != nil {
		return nil, AskKnowledgeBaseResult{}, err
	}
	matchedIDs := make([]string, 0, len(matches))
	for _, match := range matches {
		matchedIDs = append(matchedIDs, match.ID)
	}

	seed := ""
	if args.SeedConcept != nil {
		seed = strings.TrimSpace(*args.SeedConcept)
		if seed == "" {
			return nil, AskKnowledgeBaseResult{}, fmt.Errorf("seed concept cannot be empty")
		}
		if _, exists, err := getStoredConcept(conn, mcpBundleID, seed); err != nil {
			return nil, AskKnowledgeBaseResult{}, err
		} else if !exists {
			return nil, AskKnowledgeBaseResult{}, fmt.Errorf("concept %q not found", seed)
		}
	} else if len(matches) > 0 {
		seed = matches[0].ID
	}

	contextBuilder := strings.Builder{}
	contextBuilder.WriteString("Matched concept IDs:\n")
	if len(matchedIDs) == 0 {
		contextBuilder.WriteString("(none)\n")
	} else {
		for _, id := range matchedIDs {
			_, _ = fmt.Fprintf(&contextBuilder, "- `%s`\n", id)
		}
	}
	contextBuilder.WriteByte('\n')

	if seed == "" {
		contextText := "No concepts matched the query."
		return &sdk.CallToolResult{
			Content: []sdk.Content{&sdk.TextContent{Text: contextText}},
		}, AskKnowledgeBaseResult{
			Query:              args.Query,
			Context:            contextText,
			MatchedConcepts:    matchedIDs,
			ReferencedConcepts: []string{},
			Attestations:       []string{},
		}, nil
	}

	depth := assembly.DefaultOptions().MaxDepth
	if args.Depth != nil {
		depth = *args.Depth
		if depth < 0 {
			depth = 0
		} else if depth > maxServerDepth {
			depth = maxServerDepth
		}
	}

	graph, err := loadStoredAssemblyGraph(conn, mcpBundleID)
	if err != nil {
		return nil, AskKnowledgeBaseResult{}, err
	}
	storedConcepts, err := queryStoredConcepts(conn, mcpBundleID, "")
	if err != nil {
		return nil, AskKnowledgeBaseResult{}, err
	}
	conceptsByID := make(map[string]storedConcept, len(storedConcepts))
	for _, concept := range storedConcepts {
		conceptsByID[concept.ID] = concept
	}
	opts := assembly.DefaultOptions()
	opts.MaxDepth = depth
	opts.MaxCharacters = maxAskContextCharacters - contextBuilder.Len() - len("<context>\n</context>\n")
	if opts.MaxCharacters < 1 {
		return nil, AskKnowledgeBaseResult{}, fmt.Errorf("matched concept list exceeds context character limit")
	}
	opts.MaxTokens = opts.MaxCharacters / 4
	res, err := assembly.AssembleContext(graph, seed, opts)
	if err != nil {
		return nil, AskKnowledgeBaseResult{}, err
	}

	referencedIDs := make([]string, 0, len(res.Nodes))
	attestations := make([]string, 0)
	for _, nodeStat := range res.Nodes {
		referencedIDs = append(referencedIDs, nodeStat.ID)
		if concept, exists := conceptsByID[nodeStat.ID]; exists && concept.ResolvedQuery != "" {
			attestations = append(attestations, concept.ResolvedQuery)
		}
	}
	contextBuilder.WriteString(res.Context)
	contextText := contextBuilder.String()

	return &sdk.CallToolResult{
		Content: []sdk.Content{&sdk.TextContent{Text: contextText}},
	}, AskKnowledgeBaseResult{
		Query:              args.Query,
		Context:            contextText,
		SeedConcept:        seed,
		MatchedConcepts:    matchedIDs,
		ReferencedConcepts: referencedIDs,
		Attestations:       attestations,
	}, nil
}
