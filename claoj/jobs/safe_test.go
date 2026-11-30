package jobs

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSafely_RecoversPanic(t *testing.T) {
	ran := false
	Safely("x", func() {
		ran = true
		panic("boom")
	})
	require.True(t, ran, "fn ran before the panic")
}