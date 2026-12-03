// Package docs embeds documentation that is also served by the MCP app.
package docs

import _ "embed"

// GraphSpecMarkdown is the canonical graph specification document.
//
//go:embed graph-spec.md
var GraphSpecMarkdown string
