package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
)

const (
	defaultBaseURL = "https://claoj.edu.vn"
	signInFolder   = ".claoj-mcp"
)

// Config holds the three settings the MCP server reads from the environment, and
// the folder of the browser sign-in, which is used when Token is empty.
type Config struct{ Token, BaseURL, Dir, SignInDir string }

// LoadConfig reads CLAOJ_TOKEN, CLAOJ_URL and CLAOJ_DIR through getenv and
// checks them. The token is never logged and never returned in tool output.
func LoadConfig(getenv func(string) string) (Config, error) {
	token := strings.TrimSpace(getenv("CLAOJ_TOKEN"))
	home, err := os.UserHomeDir()
	if err != nil && token == "" {
		return Config{}, fmt.Errorf("CLAOJ_TOKEN is not set, and there is no home folder to keep a sign-in in: %w", err)
	}

	base := strings.TrimSpace(getenv("CLAOJ_URL"))
	if base == "" {
		base = defaultBaseURL
	}
	base = strings.TrimRight(base, "/")
	u, err := url.Parse(base)
	if err != nil {
		return Config{}, fmt.Errorf("CLAOJ_URL %q is not a valid URL: %w", base, err)
	}
	switch u.Scheme {
	case "https":
	case "http":
		switch u.Hostname() {
		case "localhost", "127.0.0.1", "::1":
		default:
			return Config{}, fmt.Errorf("CLAOJ_URL %q uses http, which is only allowed for localhost, 127.0.0.1 and [::1]", base)
		}
	case "":
		return Config{}, fmt.Errorf("CLAOJ_URL %q has no scheme; use https://claoj.edu.vn", base)
	default:
		return Config{}, fmt.Errorf("CLAOJ_URL %q uses %q, which is not supported; use https://claoj.edu.vn", base, u.Scheme)
	}
	if u.Host == "" {
		return Config{}, fmt.Errorf("CLAOJ_URL %q has no host", base)
	}

	dir := strings.TrimSpace(getenv("CLAOJ_DIR"))
	if dir == "" {
		dir, err = os.Getwd()
		if err != nil {
			return Config{}, fmt.Errorf("CLAOJ_DIR is not set and the working directory cannot be read: %w", err)
		}
	}

	return Config{Token: token, BaseURL: u.String(), Dir: dir, SignInDir: filepath.Join(home, signInFolder)}, nil
}
