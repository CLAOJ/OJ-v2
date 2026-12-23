package oidcprovider

import (
	"context"
	"errors"
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/CLAOJ/claoj/auth/tokenstore"
	"github.com/CLAOJ/claoj/models"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// endedMemory outlives a session's 15-minute access token, which keeps working
// after its sessions were ended.
const endedMemory = 20 * time.Minute

func endedKey(userID uint) string { return "oauth:ended:" + subjectOf(userID) }

// endingStore ends app access wherever all sessions of a user end: password
// change and reset, sign out everywhere, account deletion, bans, admin changes.
type endingStore struct {
	tokenstore.Store
	db *gorm.DB
}

// EndingStore wraps the session store.
func EndingStore(store tokenstore.Store, db *gorm.DB) tokenstore.Store {
	return endingStore{Store: store, db: db}
}

func (s endingStore) RevokeAllForUser(userID uint) error {
	var marked error
	// The mark comes before the delete, so an Allow under way sees one of them.
	if p := active.Load(); p != nil {
		marked = p.storage.redis.Set(context.Background(), endedKey(userID), time.Now().Unix(), endedMemory).Err()
	}
	err := errors.Join(s.Store.RevokeAllForUser(userID), marked, DeleteGrants(s.db, "user_id = ?", userID))
	if err != nil {
		// Password change and reset answer "done" all the same.
		log.Printf("oauth: end the access of user %d: %v", userID, err)
	}
	return err
}

// endedAfter reports whether the user's sessions were ended after this one began.
// Times are whole seconds, as in the session token.
func (s *Storage) endedAfter(ctx context.Context, userID uint, began int64) (bool, error) {
	ended, err := s.redis.Get(ctx, endedKey(userID)).Int64()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	return err != nil || began < ended, err
}

// apiUser is auth.OAuthToken: it opens an access token and looks it up.
func apiUser(ctx context.Context, token string) (models.AuthUser, bool, bool) {
	p := active.Load()
	if p == nil {
		return models.AuthUser{}, false, false
	}
	plain, err := p.Crypto().Decrypt(token)
	if err != nil {
		return models.AuthUser{}, false, false
	}
	tokenID, subject, _ := strings.Cut(plain, ":")
	user, full, err := p.storage.TokenUser(ctx, tokenID)
	if err != nil {
		if !errors.Is(err, errBadToken) {
			log.Printf("oauth: look up a token: %v", err)
		}
		return models.AuthUser{}, false, false
	}
	return user, full, subject == strconv.FormatUint(uint64(user.ID), 10)
}
