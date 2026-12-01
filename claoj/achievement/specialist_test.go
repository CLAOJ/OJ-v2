package achievement

import (
	"strconv"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
)

// Non-topic types get no badges; ones seeded before are switched off, not deleted.
func TestSeed_SkipsNonTopicTypes(t *testing.T) {
	database := setupSeedDB(t)
	adhoc := models.ProblemType{Name: "adhoc", FullName: "Ad hoc"}
	require.NoError(t, database.Create(&adhoc).Error)
	key := "specialist:" + strconv.Itoa(int(adhoc.ID))
	require.NoError(t, database.Create(&models.Achievement{
		Key: key, Builtin: true, Kind: "builtin", Active: true, CreatedAt: time.Now(),
	}).Error)

	require.NoError(t, Seed(database))

	require.False(t, achievementByKey(t, database, key).Active)
	var n int64
	require.NoError(t, database.Model(&models.Achievement{}).
		Where("`key` = ?", "tag_master:"+strconv.Itoa(int(adhoc.ID))).Count(&n).Error)
	require.Zero(t, n)
	require.True(t, achievementByKey(t, database, "solver").Active)
}
