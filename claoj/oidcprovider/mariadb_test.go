package oidcprovider

import (
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/models"
	"github.com/stretchr/testify/require"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// mariaDB makes a database of its own on the server in OAUTH_TEST_DSN, such as
// root:pw@tcp(127.0.0.1:3306)/, and drops it afterwards. SQLite has one writer at
// a time, so it cannot show a deadlock.
func mariaDB(t *testing.T) *gorm.DB {
	t.Helper()
	server := os.Getenv("OAUTH_TEST_DSN")
	if server == "" {
		t.Skip("OAUTH_TEST_DSN is not set")
	}
	old := config.C
	t.Cleanup(func() { config.C = old })
	config.C.App.SecretKey = "a-test-secret"

	open := func(name string) *gorm.DB {
		database, err := gorm.Open(mysql.Open(strings.TrimSuffix(server, "/")+"/"+name+"?charset=utf8mb4&parseTime=True&loc=UTC"),
			&gorm.Config{DisableForeignKeyConstraintWhenMigrating: true, Logger: logger.Default.LogMode(logger.Silent)})
		require.NoError(t, err)
		sqlDB, err := database.DB()
		require.NoError(t, err)
		sqlDB.SetMaxOpenConns(60)
		t.Cleanup(func() { sqlDB.Close() })
		return database
	}
	admin, name := open(""), "oauth_test_"+randomHex(6)
	require.NoError(t, admin.Exec("CREATE DATABASE "+name).Error)
	t.Cleanup(func() { admin.Exec("DROP DATABASE " + name) })
	database := open(name)
	require.NoError(t, database.AutoMigrate(&models.AuthUser{}, &models.Profile{},
		&models.OAuthClient{}, &models.OAuthGrant{}, &models.OAuthToken{}, &models.OAuthKey{}))
	return database
}

// A school signs in together, and half of it is signed out everywhere meanwhile.
func TestManyUsersAtOnceOnMariaDB(t *testing.T) {
	f := newFixtureOn(t, mariaDB(t))
	users := make([]models.AuthUser, 200)
	for i := range users {
		users[i] = models.AuthUser{Username: fmt.Sprintf("student%d", i), IsActive: true}
	}
	require.NoError(t, f.db.Create(&users).Error)

	signIn := func(user models.AuthUser) error {
		ctx := context.Background()
		asked, err := f.CreateAuthRequest(ctx, ask(BuiltinMCP, ScopeFull, oidc.ScopeOfflineAccess), "")
		if err != nil {
			return err
		}
		approved, err := f.Approve(ctx, asked.GetID(), user.ID)
		if err != nil {
			return fmt.Errorf("approve: %w", err)
		}
		_, refresh, _, err := f.CreateAccessAndRefreshTokens(ctx, approved, "")
		if err != nil {
			return fmt.Errorf("tokens: %w", err)
		}
		for range 2 {
			if _, refresh, err = f.refresh(refresh); err != nil {
				return fmt.Errorf("refresh: %w", err)
			}
		}
		if user.ID%2 == 0 {
			if err := DeleteGrants(f.db, "user_id = ?", user.ID); err != nil {
				return fmt.Errorf("remove: %w", err)
			}
		}
		return nil
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	failed := map[string]int{}
	next := make(chan models.AuthUser)
	for range 50 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for user := range next {
				if err := signIn(user); err != nil {
					mu.Lock()
					failed[err.Error()]++
					mu.Unlock()
				}
			}
		}()
	}
	started := time.Now()
	for _, user := range users {
		next <- user
	}
	close(next)
	wg.Wait()
	t.Logf("200 sign-ins in %v", time.Since(started))
	require.Empty(t, failed)
	require.EqualValues(t, 100, f.grants(t))
}
