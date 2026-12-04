package relatedb

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	relate "github.com/relatedb/relate/clients/go"
	embeddedDocs "github.com/wagnerjt/okf-relate/docs"
)

type RunAttestedComputationArgs struct {
	Name       string         `json:"name" jsonschema:"exact embedded computation ID or title"`
	Parameters map[string]any `json:"parameters,omitempty" jsonschema:"values for declared parameters; required parameters must be supplied"`
}

type ListAttestedComputationsArgs struct {
	Name string `json:"name,omitempty" jsonschema:"optional case-insensitive substring filter over computation ID, name, or title"`
}

type ListAttestedComputationsResult struct {
	Computations []embeddedDocs.GraphAttestedComputation `json:"computations"`
}

type RunAttestedComputationResult struct {
	ID          string                      `json:"id"`
	Name        string                      `json:"name"`
	Title       string                      `json:"title"`
	Description string                      `json:"description"`
	Status      string                      `json:"status"`
	Runtime     string                      `json:"runtime"`
	Query       string                      `json:"query"`
	Receipt     ComputationExecutionReceipt `json:"receipt"`
}

type ComputationExecutionReceipt struct {
	ExecutionID string                   `json:"execution_id"`
	QueryHash   string                   `json:"query_hash"`
	Parameters  map[string]any           `json:"parameters"`
	Result      ComputationResultPayload `json:"result"`
}

type ComputationResultPayload struct {
	Columns []string `json:"columns"`
	Rows    [][]any  `json:"rows"`
}

func (s *Server) handleListAttestedComputations(
	ctx context.Context,
	req *sdk.CallToolRequest,
	args ListAttestedComputationsArgs,
) (*sdk.CallToolResult, ListAttestedComputationsResult, error) {
	computations, err := embeddedDocs.GraphAttestedComputations()
	if err != nil {
		return nil, ListAttestedComputationsResult{}, fmt.Errorf("load embedded computations: %w", err)
	}

	filter := strings.TrimSpace(args.Name)
	if filter != "" {
		needle := strings.ToLower(filter)
		filtered := make([]embeddedDocs.GraphAttestedComputation, 0, len(computations))
		for _, computation := range computations {
			searchable := strings.ToLower(strings.Join([]string{
				computation.ID,
				computation.Name,
				computation.Title,
			}, " "))
			if strings.Contains(searchable, needle) {
				filtered = append(filtered, computation)
			}
		}
		computations = filtered
	}

	return nil, ListAttestedComputationsResult{Computations: computations}, nil
}

func (s *Server) handleRunAttestedComputation(
	ctx context.Context,
	req *sdk.CallToolRequest,
	args RunAttestedComputationArgs,
) (*sdk.CallToolResult, RunAttestedComputationResult, error) {
	name := strings.TrimSpace(args.Name)
	if name == "" {
		return nil, RunAttestedComputationResult{}, fmt.Errorf("computation name is required")
	}

	computations, err := embeddedDocs.GraphAttestedComputations()
	if err != nil {
		return nil, RunAttestedComputationResult{}, fmt.Errorf("load embedded computations: %w", err)
	}
	computation, err := findAttestedComputation(computations, name)
	if err != nil {
		return nil, RunAttestedComputationResult{}, err
	}
	parameters, err := bindAttestedComputationParameters(computation, args.Parameters, mcpBundleID)
	if err != nil {
		return nil, RunAttestedComputationResult{}, err
	}

	var executionNonce [16]byte
	if _, err := rand.Read(executionNonce[:]); err != nil {
		return nil, RunAttestedComputationResult{}, fmt.Errorf("generate computation execution ID: %w", err)
	}
	queryHash := sha256.Sum256([]byte(computation.Query))

	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.ready || s.database == nil {
		return nil, RunAttestedComputationResult{}, fmt.Errorf("Relate graph is not ready")
	}
	conn, err := s.database.Connect()
	if err != nil {
		return nil, RunAttestedComputationResult{}, fmt.Errorf("connect to Relate graph: %w", err)
	}
	defer conn.Close()

	explain, err := conn.QueryParams("EXPLAIN "+computation.Query, parameters)
	if err != nil {
		return nil, RunAttestedComputationResult{}, fmt.Errorf("explain computation %q: %w", computation.ID, err)
	}
	if explain.QueryType != relate.QueryTypeRead {
		return nil, RunAttestedComputationResult{}, fmt.Errorf("computation %q is not read-only", computation.ID)
	}

	result, err := conn.QueryParams(computation.Query, parameters)
	if err != nil {
		return nil, RunAttestedComputationResult{}, fmt.Errorf("execute computation %q: %w", computation.ID, err)
	}
	if result.QueryType != relate.QueryTypeRead || hasMutationStats(result.Stats) {
		return nil, RunAttestedComputationResult{}, fmt.Errorf("computation %q did not execute as a read-only query", computation.ID)
	}

	output := RunAttestedComputationResult{
		ID:          computation.ID,
		Name:        computation.Name,
		Title:       computation.Title,
		Description: computation.Description,
		Status:      computation.Status,
		Runtime:     computation.Runtime,
		Query:       computation.Query,
		Receipt: ComputationExecutionReceipt{
			ExecutionID: "exec_" + hex.EncodeToString(executionNonce[:]),
			QueryHash:   "sha256:" + hex.EncodeToString(queryHash[:]),
			Parameters:  parameters,
			Result: ComputationResultPayload{
				Columns: result.Columns,
				Rows:    result.Rows,
			},
		},
	}
	return nil, output, nil
}

func findAttestedComputation(computations []embeddedDocs.GraphAttestedComputation, name string) (embeddedDocs.GraphAttestedComputation, error) {
	var match *embeddedDocs.GraphAttestedComputation
	for i := range computations {
		computation := &computations[i]
		if !strings.EqualFold(name, computation.ID) &&
			!strings.EqualFold(name, computation.Name) &&
			!strings.EqualFold(name, computation.Title) {
			continue
		}
		if match != nil {
			return embeddedDocs.GraphAttestedComputation{}, fmt.Errorf("computation name %q is ambiguous; use its exact ID", name)
		}
		match = computation
	}
	if match == nil {
		return embeddedDocs.GraphAttestedComputation{}, fmt.Errorf("no embedded Attested Computation matches %q; use an exact computation ID or title", name)
	}
	return *match, nil
}

func bindAttestedComputationParameters(
	computation embeddedDocs.GraphAttestedComputation,
	supplied map[string]any,
	bundleID string,
) (map[string]any, error) {
	declared := make(map[string]embeddedDocs.GraphComputationParameter, len(computation.Parameters))
	for _, parameter := range computation.Parameters {
		declared[parameter.Name] = parameter
	}

	bundleParameter, hasBundleParameter := declared["bundleId"]
	if !hasBundleParameter || !bundleParameter.Required || !strings.EqualFold(bundleParameter.Type, "string") {
		return nil, fmt.Errorf("computation %q must declare required string parameter bundleId", computation.ID)
	}
	if _, provided := supplied["bundleId"]; provided {
		return nil, fmt.Errorf("parameter bundleId is supplied by the loaded bundle and cannot be overridden")
	}

	for name := range supplied {
		if _, ok := declared[name]; !ok {
			return nil, fmt.Errorf("computation %q does not declare parameter %q", computation.ID, name)
		}
	}

	bound := make(map[string]any, len(declared))
	bound["bundleId"] = bundleID
	for _, parameter := range computation.Parameters {
		if parameter.Name == "bundleId" {
			continue
		}
		value, provided := supplied[parameter.Name]
		if !provided || value == nil {
			if parameter.Required {
				return nil, fmt.Errorf("required parameter %q is missing for computation %q", parameter.Name, computation.ID)
			}
			bound[parameter.Name] = nil
			continue
		}
		normalized, err := normalizeComputationParameter(parameter, value)
		if err != nil {
			return nil, fmt.Errorf("invalid parameter %q for computation %q: %w", parameter.Name, computation.ID, err)
		}
		bound[parameter.Name] = normalized
	}
	return bound, nil
}

func normalizeComputationParameter(parameter embeddedDocs.GraphComputationParameter, value any) (any, error) {
	switch strings.ToLower(parameter.Type) {
	case "string":
		text, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("expected string, got %T", value)
		}
		if strings.TrimSpace(text) == "" {
			return nil, fmt.Errorf("must not be empty")
		}
		return text, nil
	case "boolean", "bool":
		boolean, ok := value.(bool)
		if !ok {
			return nil, fmt.Errorf("expected boolean, got %T", value)
		}
		return boolean, nil
	case "integer", "int":
		return integerComputationParameter(value)
	case "number", "float":
		return numberComputationParameter(value)
	case "date":
		text, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("expected ISO date string, got %T", value)
		}
		date, err := time.Parse("2006-01-02", text)
		if err != nil {
			return nil, fmt.Errorf("expected ISO date YYYY-MM-DD: %w", err)
		}
		return relate.Date{Year: int64(date.Year()), Month: int64(date.Month()), Day: int64(date.Day())}, nil
	case "datetime":
		text, ok := value.(string)
		if !ok {
			return nil, fmt.Errorf("expected RFC 3339 datetime string, got %T", value)
		}
		datetime, err := time.Parse(time.RFC3339Nano, text)
		if err != nil {
			return nil, fmt.Errorf("expected RFC 3339 datetime: %w", err)
		}
		_, offset := datetime.Zone()
		return relate.DateTime{
			Year:          int64(datetime.Year()),
			Month:         int64(datetime.Month()),
			Day:           int64(datetime.Day()),
			Hour:          int64(datetime.Hour()),
			Minute:        int64(datetime.Minute()),
			Second:        int64(datetime.Second()),
			Nanosecond:    int64(datetime.Nanosecond()),
			OffsetSeconds: int64(offset),
		}, nil
	default:
		return nil, fmt.Errorf("unsupported declared parameter type %q", parameter.Type)
	}
}

func integerComputationParameter(value any) (int64, error) {
	switch number := value.(type) {
	case int:
		return int64(number), nil
	case int8:
		return int64(number), nil
	case int16:
		return int64(number), nil
	case int32:
		return int64(number), nil
	case int64:
		return number, nil
	case uint:
		if uint64(number) > math.MaxInt64 {
			return 0, fmt.Errorf("integer is out of range")
		}
		return int64(number), nil
	case uint8:
		return int64(number), nil
	case uint16:
		return int64(number), nil
	case uint32:
		return int64(number), nil
	case uint64:
		if number > math.MaxInt64 {
			return 0, fmt.Errorf("integer is out of range")
		}
		return int64(number), nil
	case float64:
		if math.IsNaN(number) || math.IsInf(number, 0) || math.Trunc(number) != number ||
			number < math.MinInt64 || number >= float64(math.MaxInt64) {
			return 0, fmt.Errorf("expected an in-range integer")
		}
		return int64(number), nil
	case json.Number:
		integer, err := number.Int64()
		if err != nil {
			return 0, fmt.Errorf("expected an in-range integer: %w", err)
		}
		return integer, nil
	default:
		return 0, fmt.Errorf("expected integer, got %T", value)
	}
}

func numberComputationParameter(value any) (float64, error) {
	switch number := value.(type) {
	case int:
		return float64(number), nil
	case int8:
		return float64(number), nil
	case int16:
		return float64(number), nil
	case int32:
		return float64(number), nil
	case int64:
		return float64(number), nil
	case uint:
		return float64(number), nil
	case uint8:
		return float64(number), nil
	case uint16:
		return float64(number), nil
	case uint32:
		return float64(number), nil
	case uint64:
		return float64(number), nil
	case float32:
		return float64(number), nil
	case float64:
		if math.IsNaN(number) || math.IsInf(number, 0) {
			return 0, fmt.Errorf("expected a finite number")
		}
		return number, nil
	case json.Number:
		result, err := number.Float64()
		if err != nil || math.IsNaN(result) || math.IsInf(result, 0) {
			return 0, fmt.Errorf("expected a finite number")
		}
		return result, nil
	default:
		return 0, fmt.Errorf("expected number, got %T", value)
	}
}

func hasMutationStats(stats relate.Stats) bool {
	return stats.NodesCreated != 0 || stats.NodesDeleted != 0 ||
		stats.RelationshipsCreated != 0 || stats.RelationshipsDeleted != 0 ||
		stats.PropertiesSet != 0 || stats.LabelsAdded != 0 || stats.LabelsRemoved != 0 ||
		stats.IndexesAdded != 0 || stats.IndexesRemoved != 0 ||
		stats.ConstraintsAdded != 0 || stats.ConstraintsRemoved != 0
}
