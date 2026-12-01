package v2

import (
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestResolveStatementPDFPath(t *testing.T) {
	t.Run("v2-native bare filename resolves under the problem data dir", func(t *testing.T) {
		got, err := resolveStatementPDFPath("statement.pdf", "abc")
		require.NoError(t, err)
		assert.Equal(t, filepath.Clean(filepath.Join("data", "problems", "abc", "statement.pdf")), got)
	})

	t.Run("a v1-migrated media path has no local file", func(t *testing.T) {
		_, err := resolveStatementPDFPath("/pdf/e19aa92f.pdf", "abc")
		assert.True(t, errors.Is(err, errPDFMediaUnavailable))
	})

	t.Run("path traversal in a v2-native filename is rejected", func(t *testing.T) {
		_, err := resolveStatementPDFPath("../../../etc/passwd", "abc")
		assert.True(t, errors.Is(err, errPDFInvalidPath))
	})

	t.Run("an empty v2-native filename resolving to the data dir is rejected", func(t *testing.T) {
		_, err := resolveStatementPDFPath("", "abc")
		assert.True(t, errors.Is(err, errPDFInvalidPath))
	})
}
