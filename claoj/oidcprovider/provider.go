package oidcprovider

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"

	"github.com/CLAOJ/claoj/auth"
	"github.com/CLAOJ/claoj/config"
	"github.com/CLAOJ/claoj/ratelimit"
	"github.com/redis/go-redis/v9"
	"github.com/zitadel/oidc/v3/pkg/op"
	"gorm.io/gorm"
)

// mountPath is where the provider lives under the site's address.
const mountPath = "/api/oauth"

// provider joins the library with our storage and limits.
type provider struct {
	*op.Provider
	storage *Storage
	issuer  string
	limits  ratelimit.Repository
}

// active is nil until Init succeeded; the routes answer 503 then.
var active atomic.Pointer[provider]

// Init starts the provider. On an error the rest of the site can still run.
func Init(db *gorm.DB, client *redis.Client) error {
	if db == nil || client == nil {
		return errors.New("oauth: the database and Redis are required")
	}
	storage, err := newStorage(db, client)
	if err != nil {
		return err
	}
	site := config.SiteOrigins()[0]
	options := []op.Option{
		op.WithCustomTokenEndpoint(op.NewEndpoint("/token")),
		// Only the authenticated cipher: the default also reads an older one.
		op.WithCrypto(op.NewAES256GCMCrypto(deriveKey("oauth token"), "1")),
		op.WithCORSOptions(nil), // the site's own CORS rules apply
	}
	if strings.HasPrefix(site, "http://localhost") || strings.HasPrefix(site, "http://127.0.0.1") {
		options = append(options, op.WithAllowInsecure())
	}
	issuer := site + mountPath
	library, err := op.NewOpenIDProvider(issuer, &op.Config{
		CodeMethodS256: true, AuthMethodPost: true, GrantTypeRefreshToken: true,
		SupportedScopes: []string{"openid", "profile", "email"},
	}, storage, options...)
	if err != nil {
		return err
	}
	auth.OAuthToken = apiUser
	active.Store(&provider{Provider: library, storage: storage, issuer: issuer, limits: ratelimit.NewRedisRepository(client)})
	return nil
}

// Stop switches the provider off, for tests.
func Stop() { active.Store(nil) }

// HashSecret is how an app's secret is stored.
func HashSecret(secret string) string { return hashText(secret) }

func (p *provider) withIssuer(ctx context.Context) context.Context {
	return op.ContextWithIssuer(ctx, p.issuer)
}
