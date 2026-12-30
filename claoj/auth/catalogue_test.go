package auth

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// Every codename the code checks is offered or left out on purpose, and
// everything offered is checked somewhere. Otherwise the picker would hide a
// right or promise one that does nothing.
func TestCatalogueMatchesTheCode(t *testing.T) {
	codename := regexp.MustCompile(`"((?:judge|auth|admin|flatpages|redirects)\.[a-z]+_[a-z_]+)"`)
	checked := map[string]bool{}
	require.NoError(t, filepath.WalkDir("..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (d.Name() == "cmd" || d.Name() == "data") {
			return filepath.SkipDir
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.HasSuffix(path, "catalogue.go") ||
			strings.HasSuffix(path, "admin_pages.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, line := range strings.Split(string(src), "\n") {
			if strings.HasPrefix(strings.TrimSpace(line), "//") {
				continue
			}
			for _, m := range codename.FindAllStringSubmatch(line, -1) {
				checked[m[1]] = true
			}
		}
		return nil
	}))
	require.Greater(t, len(checked), 50)
	for name := range checked {
		_, offered := PermCatalogue[name]
		require.True(t, offered != permsNotOffered[name], "%s: offered or left out on purpose, not both or neither", name)
	}
	for name := range PermCatalogue {
		require.True(t, checked[name], "%s is offered but checked nowhere", name)
	}
}

func TestCatalogueIsComplete(t *testing.T) {
	levels := map[string]int{}
	for _, o := range PermObjects {
		levels[o.Key] = len(o.Levels)
	}
	seen := map[string]map[int]bool{}
	for name, info := range PermCatalogue {
		require.Contains(t, levels, info.Object, name)
		require.LessOrEqual(t, info.Level, levels[info.Object], name)
		if seen[info.Object] == nil {
			seen[info.Object] = map[int]bool{}
		}
		seen[info.Object][info.Level] = true
		require.False(t, info.Danger && info.Level > 0, "%s: a level must not switch on something dangerous", name)
	}
	for object, n := range levels {
		for level := 1; level <= n; level++ {
			require.True(t, seen[object][level], "%s has nothing at level %d", object, level)
		}
	}
	// FR-005
	for _, name := range []string{
		"judge.delete_submission", "judge.rejudge_submission_lot", "judge.contest_rating", "judge.lock_contest",
		"judge.restrict_user", "judge.deactivate_users", "auth.change_user",
	} {
		require.Zero(t, PermCatalogue[name].Level, name)
	}
}
