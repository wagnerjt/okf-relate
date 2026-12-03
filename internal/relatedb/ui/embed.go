// Package ui embeds the OKF MCP explorer as a self-contained MCP App.
package ui

import (
	"embed"
	"fmt"
	"strings"
)

//go:embed index.html app.css bridge.js markdown.js graph.js app.js
var uiFS embed.FS

// ExplorerHTML returns the self-contained explorer document served to MCP App hosts.
func ExplorerHTML() (string, error) {
	template, err := uiFS.ReadFile("index.html")
	if err != nil {
		return "", fmt.Errorf("read embedded explorer template: %w", err)
	}
	css, err := uiFS.ReadFile("app.css")
	if err != nil {
		return "", fmt.Errorf("read embedded explorer styles: %w", err)
	}
	bridge, err := uiFS.ReadFile("bridge.js")
	if err != nil {
		return "", fmt.Errorf("read embedded MCP bridge: %w", err)
	}
	markdown, err := uiFS.ReadFile("markdown.js")
	if err != nil {
		return "", fmt.Errorf("read embedded Markdown renderer: %w", err)
	}
	graph, err := uiFS.ReadFile("graph.js")
	if err != nil {
		return "", fmt.Errorf("read embedded graph renderer: %w", err)
	}
	app, err := uiFS.ReadFile("app.js")
	if err != nil {
		return "", fmt.Errorf("read embedded explorer app: %w", err)
	}

	replacer := strings.NewReplacer(
		"{{INITIAL_VIEW}}", "explorer",
		"{{APP_CSS}}", neutralizeClosingTag(string(css), "style"),
		"{{BRIDGE_JS}}", neutralizeClosingTag(string(bridge), "script"),
		"{{MARKDOWN_JS}}", neutralizeClosingTag(string(markdown), "script"),
		"{{GRAPH_JS}}", neutralizeClosingTag(string(graph), "script"),
		"{{APP_JS}}", neutralizeClosingTag(string(app), "script"),
	)
	return replacer.Replace(string(template)), nil
}

func neutralizeClosingTag(content, tag string) string {
	needle := "</" + strings.ToLower(tag)
	if len(content) < len(needle) {
		return content
	}

	var builder strings.Builder
	last := 0
	for i := 0; i <= len(content)-len(needle); {
		if !hasASCIICaseFoldPrefix(content[i:], needle) {
			i++
			continue
		}
		if builder.Len() == 0 {
			builder.Grow(len(content) + 16)
		}
		builder.WriteString(content[last:i])
		if tag == "style" {
			builder.WriteString("\\3c /")
		} else {
			builder.WriteString("<\\/")
		}
		builder.WriteString(content[i+2 : i+len(needle)])
		i += len(needle)
		last = i
	}
	if last == 0 {
		return content
	}
	builder.WriteString(content[last:])
	return builder.String()
}

func hasASCIICaseFoldPrefix(s, lowerNeedle string) bool {
	if len(s) < len(lowerNeedle) {
		return false
	}
	for i := range lowerNeedle {
		c := s[i]
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		if c != lowerNeedle[i] {
			return false
		}
	}
	return true
}
