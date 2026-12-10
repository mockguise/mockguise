// Command mockguise provides the CLI entrypoint for running and validating mockguise mappings.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/mockguise/mockguise/internal/core"
	"github.com/mockguise/mockguise/internal/filesystem"
	"github.com/mockguise/mockguise/internal/matcher"
	"github.com/mockguise/mockguise/internal/response"
	"github.com/mockguise/mockguise/internal/server"
	"github.com/mockguise/mockguise/internal/storage"
)

const (
	defaultMappingsDir = "./mappings"
	defaultHost        = "0.0.0.0"
	defaultPort        = 8080
)

type serverRunner func(ctx context.Context, srv *server.Server) error

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	code := runWithContext(ctx, os.Args[1:], os.Stdout, os.Stderr, defaultServerRunner)
	stop()
	os.Exit(code)
}

func run(args []string, stdout, stderr io.Writer) int {
	return runWithContext(context.Background(), args, stdout, stderr, defaultServerRunner)
}

func runWithContext(
	ctx context.Context,
	args []string,
	stdout, stderr io.Writer,
	runner serverRunner,
) int {
	if len(args) == 0 {
		printUsage(stderr)
		return 1
	}

	switch args[0] {
	case "serve":
		return runServe(ctx, args[1:], stdout, stderr, runner)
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

func runServe(
	ctx context.Context,
	args []string,
	stdout, stderr io.Writer,
	runner serverRunner,
) int {
	fs := flag.NewFlagSet("serve", flag.ContinueOnError)
	fs.SetOutput(stderr)
	mappingsDir := fs.String("mappings-dir", defaultMappingsDir, "directory containing YAML stub mappings")
	host := fs.String("host", defaultHost, "host address to bind")
	port := fs.Int("port", defaultPort, "port to listen on")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 1
	}

	stubs, err := filesystem.NewLoader().Load(ctx, *mappingsDir)
	if err != nil {
		_, _ = fmt.Fprintf(stderr, "load mappings failed: %v\n", err)
		return 1
	}

	store := storage.NewMemoryStubStore()
	if err := store.ReplaceAll(ctx, stubs); err != nil {
		_, _ = fmt.Fprintf(stderr, "initialize store failed: %v\n", err)
		return 1
	}

	scenarioStore := storage.NewMemoryScenarioStore()
	srv := server.New(
		server.Config{Host: *host, Port: *port, Scenarios: scenarioStore},
		store,
		matcher.NewEngineWithScenarios(scenarioStore),
		response.NewTemplateBuilder(response.NewStaticBuilder()),
	)

	_, _ = fmt.Fprintf(stdout, "serving %d stub(s) on %s:%d\n", len(stubs), *host, *port)
	if err := runner(ctx, srv); err != nil {
		_, _ = fmt.Fprintf(stderr, "server error: %v\n", err)
		return 1
	}
	return 0
}

func defaultServerRunner(ctx context.Context, srv *server.Server) error {
	if err := srv.ListenAndServe(ctx); err != nil {
		return fmt.Errorf("listen and serve: %w", err)
	}
	return nil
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
	_, _ = fmt.Fprintln(w, "  serve       Start the mock HTTP server")
	_, _ = fmt.Fprintln(w, "  validate    Validate YAML stub mappings in a directory")
}
