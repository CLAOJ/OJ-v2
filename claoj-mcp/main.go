package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// main serves the MCP protocol over stdio. Problems go to stderr, so stdout
// carries nothing but MCP messages.
func main() {
	os.Exit(run(os.Getenv, os.Stderr))
}

// run loads the settings and serves until the connection ends or the process is
// interrupted. A client that shuts down sends SIGTERM on Unix, so it ends the run
// too. It returns the exit code: 1 when something is wrong.
func run(getenv func(string) string, problems io.Writer) int {
	cfg, err := LoadConfig(getenv)
	if err != nil {
		report(problems, err)
		return 1
	}
	files, err := NewSandbox(cfg.Dir)
	if err != nil {
		report(problems, err)
		return 1
	}
	catalog, err := LoadCatalog(bundledSpec)
	if err != nil {
		report(problems, err)
		return 1
	}

	app := &App{
		Cfg:     cfg,
		Client:  NewClient(cfg),
		Catalog: catalog,
		Files:   files,
		Confirm: NewConfirmer(),
	}
	server := NewServer(app)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		report(problems, err)
		return 1
	}
	return 0
}

// report writes one problem to stderr. It never writes the token, since the
// settings are checked before a client is built.
func report(problems io.Writer, err error) {
	fmt.Fprintf(problems, "claoj-mcp: %v\n", err)
}
