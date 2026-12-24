package oidcprovider

import (
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/CLAOJ/claoj/db"
	"github.com/CLAOJ/claoj/models"
	"github.com/go-jose/go-jose/v4"
	"github.com/redis/go-redis/v9"
	"github.com/zitadel/oidc/v3/pkg/oidc"
	"github.com/zitadel/oidc/v3/pkg/op"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	requestLifetime = 15 * time.Minute
	codeLifetime    = time.Minute
	usedCodeMemory  = 10 * time.Minute
	accessLifetime  = time.Hour
	refreshLifetime = 30 * 24 * time.Hour // since the last use
	refreshGrace    = 60 * time.Second    // a client that lost the answer may ask again
	lastUsedStep    = 10 * time.Minute
)

// Storage is the library's op.Storage: unfinished sign-ins and codes in Redis,
// everything else in the database. It also holds the rules the library leaves
// open.
type Storage struct {
	db    *gorm.DB
	redis *redis.Client
	key   *signingKey
	now   func() time.Time
}

var _ op.Storage = (*Storage)(nil)

func newStorage(db *gorm.DB, client *redis.Client) (*Storage, error) {
	if err := seedBuiltin(db); err != nil {
		return nil, err
	}
	key, err := loadSigningKey(db)
	if err != nil {
		return nil, err
	}
	return &Storage{db: db, redis: client, key: key, now: time.Now}, nil
}

func requestKey(id string) string { return "oauth:req:" + id }
func codeKey(code string) string  { return "oauth:code:" + hashText(code) }
func usedKey(code string) string  { return "oauth:used:" + hashText(code) }

var (
	errRequestGone = errors.New("the sign-in request is unknown, finished or too old")
	errBadCode     = errors.New("the code is unknown, used or too old")
)

// CreateAuthRequest stores a new sign-in, after the library checked the app and
// the return address. What it refuses goes back to the app.
func (s *Storage) CreateAuthRequest(ctx context.Context, in *oidc.AuthRequest, _ string) (op.AuthRequest, error) {
	client, err := s.client(ctx, in.ClientID)
	if err != nil {
		return nil, oidc.ErrInvalidRequest().WithDescription("unknown app").WithParent(err)
	}
	switch {
	// The library would accept a plain challenge, and none from an app with a secret.
	case in.CodeChallenge == "" || in.CodeChallengeMethod != oidc.CodeChallengeMethodS256:
		return nil, oidc.ErrInvalidRequest().WithDescription("PKCE with code_challenge_method=S256 is required")
	case in.ResponseMode != "" && in.ResponseMode != oidc.ResponseModeQuery:
		return nil, oidc.ErrInvalidRequest().WithDescription("only response_mode=query is supported")
	case slices.Contains(in.Prompt, oidc.PromptNone):
		return nil, oidc.ErrLoginRequired().WithDescription("prompt=none is not supported")
	case in.MaxAge != nil: // prompt=login sets it too
		return nil, oidc.ErrInvalidRequest().WithDescription("max_age and prompt=login are not supported")
	case !slices.Contains(in.Scopes, oidc.ScopeOpenID):
		return nil, oidc.ErrInvalidScope().WithDescription("the openid scope is required")
	}
	var scopes []string
	for _, scope := range in.Scopes {
		if client.mayAsk(scope) && !slices.Contains(scopes, scope) {
			scopes = append(scopes, scope)
		}
	}
	req := &authRequest{
		ID: randomHex(16), ClientID: client.ID, RedirectURI: in.RedirectURI,
		State: in.State, Nonce: in.Nonce, Challenge: in.CodeChallenge,
		Scopes: scopes, AskAgain: slices.Contains(in.Prompt, oidc.PromptConsent),
	}
	if err := s.redis.Set(ctx, requestKey(req.ID), encode(req), requestLifetime).Err(); err != nil {
		return nil, serverError(err)
	}
	return req, nil
}

func encode(req *authRequest) []byte {
	raw, _ := json.Marshal(req) // plain strings and numbers
	return raw
}

func decode(raw string, err error) (*authRequest, error) {
	if errors.Is(err, redis.Nil) {
		return nil, errRequestGone
	}
	if err != nil {
		return nil, err
	}
	req := &authRequest{}
	if err := json.Unmarshal([]byte(raw), req); err != nil {
		return nil, err
	}
	return req, nil
}

func (s *Storage) request(ctx context.Context, id string) (*authRequest, error) {
	return decode(s.redis.Get(ctx, requestKey(id)).Result())
}

// Take removes an unfinished sign-in and returns it, for Cancel.
func (s *Storage) Take(ctx context.Context, id string) (*authRequest, error) {
	return decode(s.redis.GetDel(ctx, requestKey(id)).Result())
}

func (s *Storage) AuthRequestByID(ctx context.Context, id string) (op.AuthRequest, error) {
	req, err := s.request(ctx, id)
	if err != nil {
		return nil, err
	}
	return req, nil
}

// Approve takes the sign-in and records the user's permission. The allowed
// sign-in is never stored under its id again, because others know the id: a
// second user answering it at the same moment could put themselves in it.
func (s *Storage) Approve(ctx context.Context, id string, userID uint) (*authRequest, error) {
	req, err := s.Take(ctx, id)
	if err != nil {
		return nil, err
	}
	now := s.now()
	err = db.InTx(s.db.WithContext(ctx), func(tx *gorm.DB) error {
		grant := models.OAuthGrant{UserID: userID, ClientID: req.ClientID, Scopes: req.Scopes, CreatedAt: now, LastUsed: now}
		if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&grant).Error; err != nil {
			return err
		}
		grant = models.OAuthGrant{}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("user_id = ? AND client_id = ?", userID, req.ClientID).First(&grant).Error; err != nil {
			return err
		}
		for _, scope := range req.Scopes {
			if !slices.Contains(grant.Scopes, scope) {
				grant.Scopes = append(grant.Scopes, scope)
			}
		}
		req.UserID, req.GrantID = userID, grant.ID
		return tx.Model(&grant).Select("scopes").Updates(&grant).Error
	})
	if err != nil {
		return nil, err
	}
	return req, nil
}

type approvedKey struct{}

// withApproved hands an allowed sign-in to SaveAuthCode, which the library calls
// with only the id.
func withApproved(ctx context.Context, req *authRequest) context.Context {
	return context.WithValue(ctx, approvedKey{}, req)
}

// SaveAuthCode stores the code of the sign-in in the context.
func (s *Storage) SaveAuthCode(ctx context.Context, id, code string) error {
	req, _ := ctx.Value(approvedKey{}).(*authRequest)
	if req == nil || req.ID != id || !req.Done() {
		return errRequestGone
	}
	return s.redis.Set(ctx, codeKey(code), encode(req), codeLifetime).Err()
}

// takeCode takes a code once, in one step, and remembers it. A later call gets
// the same sign-in with "used" in front.
var takeCode = redis.NewScript(`
local fresh = redis.call('GETDEL', KEYS[1])
if fresh then
  redis.call('SET', KEYS[2], fresh, 'EX', ARGV[1])
  return {'fresh', fresh}
end
local used = redis.call('GET', KEYS[2])
if used then return {'used', used} end
return {'none', ''}`)

// AuthRequestByCode takes the code. A second use means somebody else had it, so
// it ends the access the first use gave.
func (s *Storage) AuthRequestByCode(ctx context.Context, code string) (op.AuthRequest, error) {
	found, err := takeCode.Run(ctx, s.redis, []string{codeKey(code), usedKey(code)}, int(usedCodeMemory.Seconds())).StringSlice()
	if err != nil {
		return nil, err
	}
	if found[0] == "none" {
		return nil, errBadCode
	}
	req, err := decode(found[1], nil)
	if err != nil {
		return nil, err
	}
	if found[0] == "used" {
		if err := DeleteGrants(s.db.WithContext(ctx), "id = ?", req.GrantID); err != nil {
			return nil, err
		}
		return nil, errBadCode
	}
	return req, nil
}

func (s *Storage) DeleteAuthRequest(ctx context.Context, id string) error {
	return s.redis.Del(ctx, requestKey(id)).Err()
}

func (s *Storage) client(ctx context.Context, id string) (app, error) {
	var row models.OAuthClient
	err := s.db.WithContext(ctx).Where("id = ? AND enabled = ?", id, true).First(&row).Error
	return app{row}, err
}

func (s *Storage) GetClientByClientID(ctx context.Context, id string) (op.Client, error) {
	client, err := s.client(ctx, id)
	if err != nil {
		return nil, err
	}
	return client, nil
}

func (s *Storage) AuthorizeClientIDSecret(ctx context.Context, id, secret string) error {
	client, err := s.client(ctx, id)
	if err != nil {
		return err
	}
	if client.SecretHash == "" || subtle.ConstantTimeCompare([]byte(hashText(secret)), []byte(client.SecretHash)) != 1 {
		return errors.New("wrong secret")
	}
	return nil
}

// SetUserinfoFromScopes puts only the user's number in the ID token: the library
// overwrites it with what is set here. The profile is read from userinfo.
func (s *Storage) SetUserinfoFromScopes(_ context.Context, info *oidc.UserInfo, userID, _ string, _ []string) error {
	info.Subject = userID
	return nil
}

func (s *Storage) SetUserinfoFromToken(ctx context.Context, info *oidc.UserInfo, tokenID, _, _ string) error {
	token, err := s.live(ctx, tokenID, false)
	if err != nil {
		return serverError(err) // the app would see the database's own words
	}
	info.Subject = subjectOf(token.UserID)
	if slices.Contains(token.Scopes, oidc.ScopeProfile) {
		var profile models.Profile
		if err := s.db.WithContext(ctx).Select("username_display_override").Where("user_id = ?", token.UserID).
			Take(&profile).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return serverError(err)
		}
		info.PreferredUsername, info.Name = token.Username, token.Username
		if profile.UsernameDisplayOverride != "" {
			info.Name = profile.UsernameDisplayOverride
		}
	}
	// email_verified is left out: an admin can set an address, and CLAOJ does not
	// record which ones were proven.
	if slices.Contains(token.Scopes, oidc.ScopeEmail) && token.AllowEmail {
		info.Email = token.Email
	}
	return nil
}

func (s *Storage) SigningKey(context.Context) (op.SigningKey, error) { return s.key, nil }

func (s *Storage) SignatureAlgorithms(context.Context) ([]jose.SignatureAlgorithm, error) {
	return []jose.SignatureAlgorithm{jose.RS256}, nil
}

func (s *Storage) KeySet(context.Context) ([]op.Key, error) { return []op.Key{publicKey{s.key}}, nil }

func (s *Storage) Health(ctx context.Context) error { return s.redis.Ping(ctx).Err() }

// The rest belongs to flows that are closed: JWT grants and app sign-in with a
// key, introspection, and signing out from another site.

var errClosed = errors.New("not supported")

func (s *Storage) GetKeyByIDAndClientID(context.Context, string, string) (*jose.JSONWebKey, error) {
	return nil, errClosed
}

func (s *Storage) ValidateJWTProfileScopes(context.Context, string, []string) ([]string, error) {
	return nil, errClosed
}

func (s *Storage) SetIntrospectionFromToken(context.Context, *oidc.IntrospectionResponse, string, string, string) error {
	return errClosed
}

func (s *Storage) TerminateSession(context.Context, string, string) error { return errClosed }

func (s *Storage) GetPrivateClaimsFromScopes(context.Context, string, string, []string) (map[string]any, error) {
	return nil, nil
}

// serverError keeps the cause for the log and shows the app nothing of it.
func serverError(err error) error {
	return oidc.ErrServerError().WithDescription("internal error").WithParent(err)
}
