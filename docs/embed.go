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
	Title       string `yaml:"title"`
	Description string `yaml:"description"`
}

// GraphComputationsMarkdown combines embedded graph computations and their
// execution references for the explorer's Computations section.
func GraphComputationsMarkdown() (string, error) {
	var markdown strings.Builder

	computationPaths, err := fs.Glob(attestedDocs, "computations/graph/*.md")
	if err != nil {
		return "", fmt.Errorf("find embedded graph computations: %w", err)
	}

	computationCount := 0
	for _, path := range computationPaths {
		if path == "computations/graph/index.md" {
			continue
		}

		metadata, body, err := readConcept(path)
		if err != nil {
			return "", fmt.Errorf("read embedded computation %q: %w", path, err)
		}
		computation, ok := markdownSection(body, "# Computation")
		if !ok {
			return "", fmt.Errorf("embedded computation %q has no # Computation section", path)
		}

		if computationCount == 0 {
			markdown.WriteString("## Attested Computations\n")
		}
		fmt.Fprintf(&markdown, "\n\n### %s\n\n%s\n\n%s", metadata.Title, metadata.Description, computation)
		computationCount++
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
