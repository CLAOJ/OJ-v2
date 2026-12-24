package oidcprovider

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// liveToken is a token that may be used now, with its grant, app and user.
type liveToken struct {
	Hash        string
	GrantID     uint
	Family      string
	Scopes      []string `gorm:"serializer:json"`
	RotatedAt   *time.Time
	LastUsed    time.Time
	ClientID    string
	AllowEmail  bool
	UserID      uint
	Username    string
	Email       string
	IsSuperuser bool
}

var errBadToken = errors.New("the token is unknown, expired or removed")

// live finds a token of the given kind. Everything that can end access is in the
// one query: the token, the grant, the app's switch and the user's account.
func (s *Storage) live(ctx context.Context, token string, refresh bool) (*liveToken, error) {
	if token == "" {
		return nil, errBadToken
	}
	var found liveToken
	err := s.db.WithContext(ctx).Table("oauth_token t").
		Select("t.hash, t.grant_id, t.family, t.scopes, t.rotated_at, g.last_used, g.client_id, c.allow_email, u.id AS user_id, u.username, u.email, u.is_superuser").
		Joins("JOIN oauth_grant g ON g.id = t.grant_id").
		Joins("JOIN oauth_client c ON c.id = g.client_id AND c.enabled = ?", true).
		Joins("JOIN auth_user u ON u.id = g.user_id AND u.is_active = ?", true).
		Where("t.hash = ? AND t.refresh = ? AND t.expires_at > ?", hashText(token), refresh, s.now()).
		Take(&found).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errBadToken
	}
	if err != nil {
		return nil, err
	}
	return &found, nil
}

// TokenUser is who an access token acts for, and whether it has the whole API.
func (s *Storage) TokenUser(ctx context.Context, tokenID string) (user models.AuthUser, full bool, err error) {
	token, err := s.live(ctx, tokenID, false)
	if err != nil {
		return models.AuthUser{}, false, err
	}
	if now := s.now(); now.Sub(token.LastUsed) > lastUsedStep {
		// Only for the list in Settings: a failure must not fail the request.
		s.db.WithContext(ctx).Model(&models.OAuthGrant{}).Where("id = ?", token.GrantID).UpdateColumn("last_used", now)
	}
	user = models.AuthUser{ID: token.UserID, Username: token.Username, IsSuperuser: token.IsSuperuser, IsActive: true}
	return user, slices.Contains(token.Scopes, ScopeFull), nil
}

func (s *Storage) CreateAccessToken(ctx context.Context, req op.TokenRequest) (string, time.Time, error) {
	access, _, expires, err := s.issue(ctx, req, false, "")
	return access, expires, err
}

func (s *Storage) CreateAccessAndRefreshTokens(ctx context.Context, req op.TokenRequest, current string) (string, string, time.Time, error) {
	return s.issue(ctx, req, true, current)
}

// issue makes the tokens of one sign-in. It holds the grant's row, so removing
// the app and refreshing cannot cross.
func (s *Storage) issue(ctx context.Context, req op.TokenRequest, withRefresh bool, current string) (access, refresh string, expires time.Time, err error) {
	var grantID uint
	var family string
	switch r := req.(type) {
	case *authRequest:
		grantID, family = r.GrantID, randomHex(16)
	case *refreshRequest:
		grantID, family = r.GrantID, r.Family
	default:
		return "", "", time.Time{}, oidc.ErrUnsupportedGrantType()
	}
	now := s.now()
	access, expires = randomHex(32), now.Add(accessLifetime)
	rows := []models.OAuthToken{{
		Hash: hashText(access), GrantID: grantID, Family: family, Scopes: req.GetScopes(), ExpiresAt: expires,
	}}
	if withRefresh {
		refresh = randomHex(32)
		rows = append(rows, models.OAuthToken{
			Hash: hashText(refresh), GrantID: grantID, Family: family, Refresh: true,
			Scopes: req.GetScopes(), ExpiresAt: now.Add(refreshLifetime),
		})
	}
	err = db.InTx(s.db.WithContext(ctx), func(tx *gorm.DB) error {
		var grant models.OAuthGrant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&grant, grantID).Error; err != nil {
			return err
		}
		// The account can have been closed since the user clicked Allow.
		if err := tx.Select("id").Where("id = ? AND is_active = ?", grant.UserID, true).
			First(&models.AuthUser{}).Error; err != nil {
			return err
		}
		if current != "" {
			// Read again under the lock: the sign-in may have ended meanwhile.
			var old models.OAuthToken
			if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&old, "hash = ?", hashText(current)).Error; err != nil {
				return err
			}
			if old.RotatedAt == nil {
				if err := tx.Model(&old).Update("rotated_at", now).Error; err != nil {
					return err
				}
			}
		}
		// Found first and deleted by key: deleting by grant_id locks the gap after
		// it, where other users' new tokens go.
		var expired []string
		if err := tx.Model(&models.OAuthToken{}).Where("grant_id = ? AND expires_at <= ?", grantID, now).
			Pluck("hash", &expired).Error; err != nil {
			return err
		}
		if len(expired) > 0 {
			if err := tx.Where("hash IN ?", expired).Delete(&models.OAuthToken{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Model(&grant).UpdateColumn("last_used", now).Error; err != nil {
			return err
		}
		return tx.Create(&rows).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return "", "", time.Time{}, oidc.ErrInvalidGrant().WithDescription("access was removed")
	}
	if err != nil {
		return "", "", time.Time{}, serverError(err)
	}
	return access, refresh, expires, nil
}

// TokenRequestByRefreshToken accepts a refresh token once, and again within the
// grace. Later use means a copy is around, so that sign-in ends.
func (s *Storage) TokenRequestByRefreshToken(ctx context.Context, token string) (op.RefreshTokenRequest, error) {
	found, err := s.live(ctx, token, true)
	if err != nil {
		return nil, err
	}
	if found.RotatedAt != nil && s.now().Sub(*found.RotatedAt) > refreshGrace {
		if err := s.endFamily(ctx, found.GrantID, found.Family); err != nil {
			return nil, err
		}
		return nil, errBadToken
	}
	return &refreshRequest{liveToken: *found, scopes: found.Scopes}, nil
}

// endFamily ends one sign-in. It takes the grant's row first, as issue does, so
// a refresh under way cannot add a token afterwards.
func (s *Storage) endFamily(ctx context.Context, grantID uint, family string) error {
	return db.InTx(s.db.WithContext(ctx), func(tx *gorm.DB) error {
		var grants []models.OAuthGrant
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("id = ?", grantID).Find(&grants).Error; err != nil {
			return err
		}
		return tx.Where("family = ?", family).Delete(&models.OAuthToken{}).Error
	})
}

func (s *Storage) GetRefreshTokenInfo(ctx context.Context, clientID, token string) (string, string, error) {
	found, err := s.live(ctx, token, true)
	if errors.Is(err, errBadToken) || (err == nil && found.ClientID != clientID) {
		return "", "", op.ErrInvalidRefreshToken
	}
	if err != nil {
		return "", "", err
	}
	return subjectOf(found.UserID), token, nil
}

// RevokeToken ends the sign-in the token belongs to. An unknown token is fine.
func (s *Storage) RevokeToken(ctx context.Context, token, _, clientID string) *oidc.Error {
	var row models.OAuthToken
	err := s.db.WithContext(ctx).Take(&row, "hash = ?", hashText(token)).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	var grant models.OAuthGrant
	if err == nil {
		err = s.db.WithContext(ctx).Take(&grant, row.GrantID).Error
	}
	if err != nil {
		return oidc.ErrServerError().WithDescription("internal error").WithParent(err)
	}
	if grant.ClientID != clientID {
		return oidc.ErrInvalidClient().WithDescription("the token belongs to another app")
	}
	if err := s.endFamily(ctx, row.GrantID, row.Family); err != nil {
		return oidc.ErrServerError().WithDescription("internal error").WithParent(err)
	}
	return nil
}

// DeleteGrants ends the access of every grant the condition matches.
func DeleteGrants(database *gorm.DB, where string, args ...any) error {
	return db.InTx(database, func(tx *gorm.DB) error {
		var ids []uint
		if err := tx.Model(&models.OAuthGrant{}).Clauses(clause.Locking{Strength: "UPDATE"}).
			Where(where, args...).Pluck("id", &ids).Error; err != nil || len(ids) == 0 {
			return err
		}
		if err := tx.Where("grant_id IN ?", ids).Delete(&models.OAuthToken{}).Error; err != nil {
			return err
		}
		return tx.Where("id IN ?", ids).Delete(&models.OAuthGrant{}).Error
	})
}
