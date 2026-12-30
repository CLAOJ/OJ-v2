package main

import (
	"bytes"
	"testing"

	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func TestReport(t *testing.T) {
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{DisableForeignKeyConstraintWhenMigrating: true})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{}, &models.MiscConfig{}, &models.Comment{},
		&models.BlogPost{}, &models.Ticket{}, &models.Problem{}, &models.Contest{}, &models.Solution{}, &models.Suggestion{}, &models.Exam{}))
	for i, u := range []struct {
		name   string
		stored int
	}{{"right", 0}, {"small", 3}, {"large", -40}} {
		user := models.AuthUser{ID: uint(50 + i), Username: u.name}
		require.NoError(t, database.Create(&user).Error)
		require.NoError(t, database.Omit(clause.Associations).Create(&models.Profile{UserID: user.ID, ContributionPoints: u.stored}).Error)
	}
	var out bytes.Buffer
	require.NoError(t, report(database, &out))
	require.Equal(t, "username,stored,new,difference\nlarge,-40,0,40\nsmall,3,0,-3\n", out.String())

	var stored []int
	require.NoError(t, database.Model(&models.Profile{}).Order("id").Pluck("contribution_points", &stored).Error)
	require.Equal(t, []int{0, 3, -40}, stored, "it only reads")
}
