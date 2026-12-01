package bridge

import (
	"testing"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

func TestWatcherStep(t *testing.T) {
	ac := "AC"
	w := &watcher{last: 10, seen: map[uint]string{}}
	var got []uint
	pub := func(r watchRow) { got = append(got, r.ID) }

	w.step([]watchRow{{ID: 11, Status: "QU"}}, pub)                    // new: published, tracked
	w.step([]watchRow{{ID: 11, Status: "QU"}}, pub)                    // unchanged: skipped
	w.step([]watchRow{{ID: 11, Status: "G", CurrentTestcase: 2}}, pub) // progress: published
	w.step([]watchRow{{ID: 11, Status: "D", Result: &ac}}, pub)        // done: published, dropped
	w.step([]watchRow{{ID: 12, Status: "D", Result: &ac}}, pub)        // new and already done

	if len(got) != 4 || got[0] != 11 || got[3] != 12 {
		t.Fatalf("published %v, want [11 11 11 12]", got)
	}
	if len(w.seen) != 0 || w.last != 12 {
		t.Fatalf("seen=%v last=%d, want empty and 12", w.seen, w.last)
	}
}

// v1 still grades through its own bridge: an AC the watcher sees finish must
// reach the streak (and achievements) just like a v2-graded one.
func TestWatcher_ExternalACRefreshesStreak(t *testing.T) {
	setupEventDB(t)
	ac := "AC"
	require.NoError(t, db.DB.Model(&models.Problem{}).Where("id = 1").Update("is_public", true).Error)
	require.NoError(t, db.DB.Model(&models.Submission{}).Where("id = 7").
		Updates(map[string]any{"status": "D", "result": ac}).Error)

	publishChange(watchRow{ID: 7, Status: "D", Result: &ac})

	var row models.UserStreak
	require.NoError(t, db.DB.Where("user_id = ?", 1).First(&row).Error)
	require.Equal(t, 1, row.Current)
}
