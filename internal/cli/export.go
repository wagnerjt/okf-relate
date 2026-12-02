package cli

import (
	"flag"
	"fmt"
	"path/filepath"
	"uuid"

	"github.com/abcubed3/okf/pkg/parser"
	"github.com/wagnerjt/okf-relate/internal/relatedb"
)

func printExportUsage() {
	fmt.Println("Usage: okf-relate export <type> [flags]")
	fmt.Println("\nAvailable export types:")
	fmt.Println("  relate      Export OKF bundle to a relatedb-compatible format (.rl)")
}

// RunExport routes the export subcommand execution to the appropriate format exporter.
func RunExport(args []string) error {
	if len(args) < 1 {
		printExportUsage()
		return fmt.Errorf("missing export type")
	}

	exportType := args[0]
	cmdArgs := args[1:]
	switch exportType {
	case "relatedb", "relate":
		return runExportRelateDB(cmdArgs)
	default:
		fmt.Printf("Unknown export type: %s\n\n", exportType)
		printExportUsage()
		return fmt.Errorf("unknown export type: %s", exportType)
	}
}

// runExportRelateDB handles the 'export relate' subcommand.
func runExportRelateDB(args []string) error {
	fs := flag.NewFlagSet("export relate", flag.ContinueOnError)
	bundlePath := fs.String("bundle", ".", "Path to the OKF knowledge bundle directory")
	bundleId := fs.String("bundle-id", uuid.New().String(), "Identifier for the OKF knowledge bundle")
	outputPath := fs.String("output", "graph.rl", "Output path for the generated relatedb schema file")
	if err := fs.Parse(args); err != nil {
		return err
	}

	localPath, cleanup, err := parser.ResolvePath(*bundlePath)
	if err != nil {
		return fmt.Errorf("failed to resolve bundle path: %w", err)
	}
	defer cleanup()

	absBundlePath, err := filepath.Abs(localPath)
	if err != nil {
		return fmt.Errorf("failed to resolve absolute path for bundle: %w", err)
	}

	absOutputPath, err := filepath.Abs(*outputPath)
	if err != nil {
		return fmt.Errorf("failed to resolve absolute path for output: %w", err)
	}

	err = relatedb.Export(absBundlePath, *bundleId, absOutputPath)
	if err != nil {
		return fmt.Errorf("failed to export bundle to RelateDB (.rl): %w", err)
	}

	fmt.Printf("Successfully exported OKF bundle to RelateDB (.rl) at %s! 🎉\n", absOutputPath)
	return nil
}
