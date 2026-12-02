package cli

import (
	"fmt"
)

var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

func Execute(args []string, version, commit, date string) error {
	Version = version
	Commit = commit
	Date = date

	if len(args) == 0 {
		printUsage()
		return nil
	}

	subcommand := args[0]
	cmdArgs := args[1:]

	switch subcommand {
	case "mcp":
		return RunMCP(cmdArgs)
	case "export":
		return RunExport(cmdArgs)
	case "version", "-v", "--version", "-version":
		printVersion()
		return nil
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		fmt.Printf("Unknown command: %s\n\n", subcommand)
		printUsage()
		return fmt.Errorf("unknown command: %s", subcommand)
	}
}

func printVersion() {
	fmt.Printf("okf-relate version %s (commit: %s, built at: %s)\n", Version, Commit, Date)
}

func printUsage() {
	fmt.Println("okf-relate CLI — Open Knowledge Format Tool for RelateDB")
	fmt.Println("\nUsage:")
	fmt.Println("  okf-relate <command> [arguments]")
	fmt.Println("\nAvailable Commands:")
	fmt.Println("  mcp [flags]              Start the okf-relate MCP (Model Context Protocol) Server")
	fmt.Println("  export <type> [flags]    Export OKF bundles to other structured metadata formats")
	fmt.Println("  version, -v, --version   Print version information")
	fmt.Println("  help, -h, --help         Display help information")
}
