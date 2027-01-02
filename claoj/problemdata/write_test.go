package problemdata

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/CLAOJ/claoj/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// The judges read YAML 1.1, where 1e+06 is a text and not a number.
func TestWritePoints(t *testing.T) {
	old := config.C
	t.Cleanup(func() { config.C = old })
	config.C.App.ProblemDataRoot = t.TempDir()
	cases := []Case{{Points: 0.25, Batched: []Case{{In: "1", Out: "1"}}}}
	for _, points := range []float64{2, 2.5, 1000000, 0.00001, 123456789012} {
		cases = append(cases, Case{In: "1", Out: "1", Points: points})
	}
	_, err := Write("p", cases, func(string) ([]byte, error) { return nil, nil })
	require.NoError(t, err)
	raw, err := os.ReadFile(filepath.Join(config.C.App.ProblemDataRoot, "p", "init.yml"))
	require.NoError(t, err)
	for _, line := range []string{"points: 0.25\n", "points: 2\n", "points: 2.5\n", "points: 1000000\n", "points: 0.00001\n", "points: 123456789012\n"} {
		assert.Contains(t, string(raw), line)
	}
}
