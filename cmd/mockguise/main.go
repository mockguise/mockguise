// Command mockguise provides the CLI entrypoint for running and validating mockguise mappings.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/mockguise/mockguise/internal/core"
	"github.com/mockguise/mockguise/internal/filesystem"
)

const defaultMappingsDir = "./mappings"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 1
	}

	switch args[0] {
	case "validate":
		return runValidate(args[1:], stdout, stderr)
	case "help", "-h", "--help":
		printUsage(stdout)
		return 0
	default:
		_, _ = fmt.Fprintf(stderr, "unknown command: %s\n\n", args[0])
		printUsage(stderr)
		return 1
	}
}

func runValidate(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("validate", flag.ContinueOnError)
	fs.SetOutput(stderr)
	mappingsDir := fs.String("mappings-dir", defaultMappingsDir, "directory containing YAML stub mappings")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}

	loader := filesystem.NewLoader()
	valErrs, err := loader.Validate(context.Background(), *mappingsDir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "validate failed: %v\n", err)
		return 1
	}

	if len(valErrs) > 0 {
		for _, ve := range valErrs {
			_, _ = fmt.Fprintln(stderr, formatValidationError(ve))
		}
		return 1
	}

	_, _ = fmt.Fprintf(stdout, "mappings in %s are valid\n", *mappingsDir)
	return 0
}

func formatValidationError(ve core.ValidationError) string {
	if ve.Field != "" {
		return fmt.Sprintf("%s:%d (%s): %s", ve.File, ve.Line, ve.Field, ve.Message)
	}
	return fmt.Sprintf("%s:%d: %s", ve.File, ve.Line, ve.Message)
}

func printUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, "Usage:")
	_, _ = fmt.Fprintln(w, "  mockguise <command> [flags]")
	_, _ = fmt.Fprintln(w, "")
	_, _ = fmt.Fprintln(w, "Commands:")
	_, _ = fmt.Fprintln(w, "  validate    Validate YAML stub mappings in a directory")
}
