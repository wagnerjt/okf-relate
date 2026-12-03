// Package docs embeds documentation that is also served by the MCP app.
package docs

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// GraphSpecMarkdown is the canonical graph specification document.
//
//go:embed graph-spec.md
var GraphSpecMarkdown string

//go:embed computations/graph references
var attestedDocs embed.FS

type conceptMetadata struct {
	Title       string                      `yaml:"title"`
	Description string                      `yaml:"description"`
	Type        string                      `yaml:"type"`
	Status      string                      `yaml:"status"`
	Runtime     string                      `yaml:"runtime"`
	Parameters  []GraphComputationParameter `yaml:"parameters"`
}

type GraphComputationParameter struct {
	Name     string `yaml:"name" json:"name"`
	Type     string `yaml:"type" json:"type"`
	Required bool   `yaml:"required" json:"required"`
}

type GraphAttestedComputation struct {
	ID          string                      `json:"id"`
	Name        string                      `json:"name"`
	Title       string                      `json:"title"`
	Description string                      `json:"description"`
	Status      string                      `json:"status"`
	Runtime     string                      `json:"runtime"`
	Parameters  []GraphComputationParameter `json:"parameters"`
	Query       string                      `json:"query"`
}

// GraphComputationsMarkdown combines embedded graph computations and their
// execution references for the explorer's Computations section.
func GraphComputationsMarkdown() (string, error) {
	var markdown strings.Builder

	computations, err := GraphAttestedComputations()
	if err != nil {
		return "", err
	}
	for i, computation := range computations {
		if i == 0 {
			markdown.WriteString("## Attested Computations\n")
		}
		fmt.Fprintf(&markdown, "\n\n### %s\n\n%s\n\n```cypher\n%s\n```", computation.Title, computation.Description, computation.Query)
		if len(computation.Parameters) > 0 {
			markdown.WriteString("\n\n**Parameters:** ")
			for j, parameter := range computation.Parameters {
				if j > 0 {
					markdown.WriteString(", ")
				}
				markdown.WriteString("`$")
				markdown.WriteString(parameter.Name)
				markdown.WriteString("` (")
				markdown.WriteString(parameter.Type)
				if parameter.Required {
					markdown.WriteString(", required")
				} else {
					markdown.WriteString(", optional")
				}
				markdown.WriteString(")")
			}
		}
	}

	referencePaths, err := markdownPaths("references")
	if err != nil {
		return "", fmt.Errorf("find embedded computation references: %w", err)
	}
	for i, path := range referencePaths {
		metadata, body, err := readConcept(path)
		if err != nil {
			return "", fmt.Errorf("read embedded reference %q: %w", path, err)
		}

		if i == 0 {
			markdown.WriteString("\n\n## Execution and Attestation References\n")
		}
		fmt.Fprintf(&markdown, "\n\n### %s\n\n%s\n\n%s", metadata.Title, metadata.Description, body)
	}

	return markdown.String(), nil
}

// GraphAttestedComputations returns executable payloads from the embedded
// graph computation concepts.
func GraphAttestedComputations() ([]GraphAttestedComputation, error) {
	computationPaths, err := fs.Glob(attestedDocs, "computations/graph/*.md")
	if err != nil {
		return nil, fmt.Errorf("find embedded graph computations: %w", err)
	}

	computations := make([]GraphAttestedComputation, 0, len(computationPaths))
	for _, path := range computationPaths {
		if path == "computations/graph/index.md" {
			continue
		}

		metadata, body, err := readConcept(path)
		if err != nil {
			return nil, fmt.Errorf("read embedded computation %q: %w", path, err)
		}
		if metadata.Type != "Attested Computation" {
			return nil, fmt.Errorf("embedded graph concept %q has type %q, want Attested Computation", path, metadata.Type)
		}
		query, err := cypherComputation(body)
		if err != nil {
			return nil, fmt.Errorf("read computation query from %q: %w", path, err)
		}

		parameterNames := make(map[string]bool, len(metadata.Parameters))
		for _, parameter := range metadata.Parameters {
			if parameter.Name == "" || parameter.Type == "" {
				return nil, fmt.Errorf("computation %q has a parameter missing name or type", path)
			}
			if parameterNames[parameter.Name] {
				return nil, fmt.Errorf("computation %q declares parameter %q more than once", path, parameter.Name)
			}
			parameterNames[parameter.Name] = true
		}

		computationID := strings.TrimSuffix(path, ".md")
		name := computationID[strings.LastIndex(computationID, "/")+1:]
		computations = append(computations, GraphAttestedComputation{
			ID:          computationID,
			Name:        name,
			Title:       metadata.Title,
			Description: metadata.Description,
			Status:      metadata.Status,
			Runtime:     metadata.Runtime,
			Parameters:  metadata.Parameters,
			Query:       query,
		})
	}

	return computations, nil
}

func cypherComputation(body string) (string, error) {
	section, ok := markdownSection(body, "# Computation")
	if !ok {
		return "", fmt.Errorf("missing # Computation section")
	}
	lines := strings.Split(section, "\n")
	if len(lines) < 3 || strings.TrimSpace(lines[0]) != "```cypher" {
		return "", fmt.Errorf("expected a fenced cypher block")
	}
	if strings.TrimSpace(lines[len(lines)-1]) != "```" {
		return "", fmt.Errorf("unterminated cypher block")
	}
	query := strings.TrimSpace(strings.Join(lines[1:len(lines)-1], "\n"))
	if query == "" {
		return "", fmt.Errorf("cypher block is empty")
	}
	return query, nil
}

// GraphHelpMarkdown combines the graph specification and computation reference content.
func GraphHelpMarkdown() (string, error) {
	computations, err := GraphComputationsMarkdown()
	if err != nil {
		return "", err
	}
	return strings.TrimRight(GraphSpecMarkdown, "\n") + "\n\n" + computations, nil
}

func markdownPaths(root string) ([]string, error) {
	var paths []string
	err := fs.WalkDir(attestedDocs, root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && strings.HasSuffix(path, ".md") {
			paths = append(paths, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(paths)
	return paths, nil
}

func readConcept(path string) (conceptMetadata, string, error) {
	raw, err := attestedDocs.ReadFile(path)
	if err != nil {
		return conceptMetadata{}, "", err
	}

	content := strings.ReplaceAll(string(raw), "\r\n", "\n")
	if !strings.HasPrefix(content, "---\n") {
		return conceptMetadata{}, "", fmt.Errorf("missing YAML frontmatter")
	}
	frontmatterEnd := strings.Index(content[len("---\n"):], "\n---")
	if frontmatterEnd < 0 {
		return conceptMetadata{}, "", fmt.Errorf("unterminated YAML frontmatter")
	}
	frontmatterStart := len("---\n")
	var metadata conceptMetadata
	if err := yaml.Unmarshal([]byte(content[frontmatterStart:frontmatterStart+frontmatterEnd]), &metadata); err != nil {
		return conceptMetadata{}, "", fmt.Errorf("parse YAML frontmatter: %w", err)
	}
	if metadata.Title == "" || metadata.Description == "" {
		return conceptMetadata{}, "", fmt.Errorf("frontmatter must include title and description")
	}

	bodyStart := frontmatterStart + frontmatterEnd + len("\n---")
	return metadata, strings.TrimSpace(content[bodyStart:]), nil
}

func markdownSection(markdown, heading string) (string, bool) {
	lines := strings.Split(markdown, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == heading {
			section := strings.TrimSpace(strings.Join(lines[i+1:], "\n"))
			return section, section != ""
		}
	}
	return "", false
}
