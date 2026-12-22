package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func envFrom(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestLoadConfig(t *testing.T) {
	t.Run("no token", func(t *testing.T) {
		cfg, err := LoadConfig(envFrom(nil))
		require.NoError(t, err)
		require.Empty(t, cfg.Token)
		home, err := os.UserHomeDir()
		require.NoError(t, err)
		require.Equal(t, filepath.Join(home, ".claoj-mcp"), cfg.SignInDir)
	})

	t.Run("defaults", func(t *testing.T) {
		cwd, err := os.Getwd()
		require.NoError(t, err)
		cfg, err := LoadConfig(envFrom(map[string]string{"CLAOJ_TOKEN": "tok"}))
		require.NoError(t, err)
		require.Equal(t, "tok", cfg.Token)
		require.Equal(t, "https://claoj.edu.vn", cfg.BaseURL)
		require.Equal(t, cwd, cfg.Dir)
	})

	t.Run("http only on localhost", func(t *testing.T) {
		_, err := LoadConfig(envFrom(map[string]string{"CLAOJ_TOKEN": "t", "CLAOJ_URL": "http://example.com"}))
		require.Error(t, err)
		cfg, err := LoadConfig(envFrom(map[string]string{"CLAOJ_TOKEN": "t", "CLAOJ_URL": "http://localhost:8080"}))
		require.NoError(t, err)
		require.Equal(t, "http://localhost:8080", cfg.BaseURL)
	})

	t.Run("trailing slash is removed", func(t *testing.T) {
		cfg, err := LoadConfig(envFrom(map[string]string{"CLAOJ_TOKEN": "t", "CLAOJ_URL": "https://claoj.edu.vn/"}))
		require.NoError(t, err)
		require.Equal(t, "https://claoj.edu.vn", cfg.BaseURL)
	})

	t.Run("explicit dir", func(t *testing.T) {
		cfg, err := LoadConfig(envFrom(map[string]string{"CLAOJ_TOKEN": "t", "CLAOJ_DIR": "/tmp/x"}))
		require.NoError(t, err)
		require.Equal(t, "/tmp/x", cfg.Dir)
	})
}
