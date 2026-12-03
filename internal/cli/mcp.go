package cli

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/abcubed3/okf/pkg/parser"
	"github.com/wagnerjt/okf-relate/internal/relatedb"
)

// RunMCP starts the MCP (Model Context Protocol) server over either Stdio or HTTP transport.
func RunMCP(args []string) error {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	bundlePath := fs.String("bundle", ".", "Path to the OKF knowledge bundle directory")
	port := fs.Int("port", 8080, "Port for HTTP transport server")
	if err := fs.Parse(args); err != nil {
		return err
	}

	localPath, cleanup, err := parser.ResolvePath(*bundlePath)
	if err != nil {
		return fmt.Errorf("failed to resolve bundle path: %w", err)
	}
	defer cleanup()

	absPath, err := filepath.Abs(localPath)
	if err != nil {
		return fmt.Errorf("failed to resolve absolute path for bundle: %w", err)
	}

	loadStarted := time.Now()
	srv, err := relatedb.NewMCPServer(absPath)
	if err != nil {
		return fmt.Errorf("failed to initialize MCP server: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Parsed and loaded OKF bundle in %s\n", time.Since(loadStarted))

	addr := fmt.Sprintf(":%d", *port)
	fmt.Fprintf(os.Stderr, "Starting okf-relate MCP Server over HTTP at http://localhost%s...\n", addr)
	if err := srv.StartHTTP(addr); err != nil {
		return fmt.Errorf("server failed: %w", err)
	}
	return nil
}
