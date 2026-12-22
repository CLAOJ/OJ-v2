package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const usage = `usage: claoj-mcp           serve an MCP client on stdin and stdout
       claoj-mcp login     sign in to CLAOJ with the browser
       claoj-mcp logout    end that sign-in and delete it from this computer
`

// main serves the MCP protocol over stdio. Problems go to stderr, so stdout
// carries nothing but MCP messages.
func main() {
	os.Exit(run(os.Args[1:], os.Getenv, os.Stderr, openBrowser))
}

// run loads the settings and serves until the connection ends or the process is
// interrupted. A client that shuts down sends SIGTERM on Unix, so it ends the run
// too. It returns the exit code: 1 when something is wrong.
func run(args []string, getenv func(string) string, problems io.Writer, browser func(string) error) int {
	if len(args) > 1 || (len(args) == 1 && args[0] != "login" && args[0] != "logout") {
		fmt.Fprint(problems, usage)
		return 2
	}
	cfg, err := LoadConfig(getenv)
	if err != nil {
		report(problems, err)
		return 1
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(args) == 1 {
		if err := signInCommand(ctx, args[0], cfg, problems, browser); err != nil {
			report(problems, err)
			return 1
		}
		return 0
	}
	files, err := NewSandbox(cfg.Dir, cfg.SignInDir)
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
		Browser: browser,
	}
	server := NewServer(app)

	if err := server.Run(ctx, &mcp.StdioTransport{}); err != nil {
		report(problems, err)
		return 1
	}
	return 0
}

// signInCommand runs "login" or "logout".
func signInCommand(ctx context.Context, command string, cfg Config, out io.Writer, browser func(string) error) error {
	saved := newSavedSignIn(cfg)
	if command == "logout" {
		if err := saved.Logout(ctx); err != nil {
			return err
		}
		fmt.Fprintln(out, "Signed out.")
		return nil
	}
	if cfg.Token != "" {
		return errors.New(tokenIsSet)
	}
	address, done, err := saved.Start(browser)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Press Allow in your browser. If no page opened, open this address on this computer:\n%s\n", address)
	select {
	case err := <-done:
		if err != nil {
			return errors.New(saved.held.redact(err.Error()))
		}
	case <-ctx.Done():
		return errors.New("stopped before the sign-in was finished")
	}
	fmt.Fprintln(out, "Signed in. Every claoj-mcp on this computer without CLAOJ_TOKEN uses this sign-in.")
	return nil
}

// report writes one problem to stderr. It never writes a token.
func report(problems io.Writer, err error) {
	fmt.Fprintf(problems, "claoj-mcp: %v\n", err)
}
