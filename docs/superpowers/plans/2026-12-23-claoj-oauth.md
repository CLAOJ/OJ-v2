# Sign in with CLAOJ Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** CLAOJ is an OpenID Connect provider other sites can use, and `claoj-mcp` signs in with it or with an API key.

**Architecture:** `claoj/oidcprovider` implements the storage of `zitadel/oidc` on MariaDB (apps, grants, tokens, key) and Redis (unfinished sign-ins, codes), and mounts only the needed library handlers under `/api/oauth`. The Allow page is a Next.js page on two CSRF-protected endpoints. `auth/middleware.go` learns one more token kind. `claoj-mcp` gets a token source: API key, or a saved sign-in that refreshes itself.

**Tech Stack:** Go 1.25, gin, gorm, go-redis, `github.com/zitadel/oidc/v3` v3.50.0, Next.js, next-intl, React Query, `golang.org/x/oauth2` (MCP).

**Spec:** `docs/superpowers/specs/2026-12-23-claoj-oauth-design.md`

## Global Constraints

- Branch `feat/claoj-oauth` in `D:/Coding/CLAOJ/OJ-v2-mcp`. Never push. Never touch `D:/Coding/CLAOJ/OJ-v2`.
- `zitadel/oidc` is exactly v3.50.0; `go 1.25` in `claoj/go.mod` stays. It is the only new backend dependency; the MCP gets none (`x/oauth2` is already indirect there).
- Tests never contact claoj.edu.vn. Backend tests use in-memory sqlite and miniredis, as existing ones do.
- Lifetimes: code 1 minute, access token 1 hour, refresh token 30 days since last use, refresh reuse tolerated for 60 seconds, unfinished sign-in 15 minutes.
- Tokens, codes and app secrets are stored only as SHA-256 hex, and never logged or put in an error text.
- Every mounted `/api/` route is in `docs/openapi/openapi.yaml` (`TestOpenAPIMatchesRoutes`), and `claoj-mcp/openapi.yaml` is its copy (`cp docs/openapi/openapi.yaml claoj-mcp/openapi.yaml`).
- Every UI text is in `claoj-web/src/i18n/en.json` and `vi.json`.
- API keys and normal sign-in behave exactly as before.
- Commits end with `Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>`.

## What the library does by default, and what we do instead

Found by reading v3.50.0. Each line has a test in the task named.

| Library | Ours | Task |
|---|---|---|
| Accepts PKCE `plain`, and no PKCE from an app with a secret | `CreateAuthRequest` refuses anything but S256 | 2 |
| `/authorize/callback?id=` gives the code to anyone who knows the request id once the user allowed it | Not mounted. The Allow call returns the redirect to the browser that clicked | 3 |
| `email` and `offline_access` pass for every app | `CreateAuthRequest` drops what the app may not have | 2 |
| A code is looked up, then deleted | Taken atomically; a second use deletes the grant | 2 |
| An ID token can pass as an access token with an empty token id | An empty or unknown id is refused | 2 |
| Tokens accepted in the URL (would reach the request log) | The query string is dropped on token, userinfo and revoke | 3 |
| Discovery lists introspection, device and JWT grants | We serve a trimmed document, and those are not mounted | 3 |
| CORS open to every site | `WithCORSOptions(nil)` | 3 |

## Review Focus

- **Many students behind one school address sign in at once:** none is refused by a rate limit. (Task 3)
- **Two MCP processes refresh at the same moment:** both keep working. (Tasks 2, 8)
- **The browser session's access token expired while the Allow page was open:** the click still works through the normal refresh. (Task 6)
- **`SITE_URL` empty or invalid:** the rest of CLAOJ starts and works; `/api/oauth/*` answers 503. (Task 3)
- **A refresh when the network drops after the server rotated the token:** the old token works again within 60 seconds. (Tasks 2, 8)

---

### Task 1: Tables and settings

**Files:** Create `claoj/models/oauth_provider.go`, `claoj/oidcprovider/keys.go`, `keys_test.go`. Modify `claoj/models/v2_owned.go`, `claoj/go.mod`, `docs/deployment.md` (table list).

**Interfaces — produces:**

```go
// models
type OAuthClient struct { ID string /* pk, size 32 */; Name string /* 100 */; Website string /* 255 */
    SecretHash string /* 64, "" = public */; RedirectURIs []string /* serializer:json, text */
    AllowEmail, Enabled bool; CreatedAt time.Time }                    // oauth_client
type OAuthGrant struct { ID, UserID uint; ClientID string; Scopes []string /* json */
    CreatedAt, LastUsed time.Time }                                    // oauth_grant, unique (user_id, client_id)
type OAuthToken struct { Hash string /* pk, 64 */; GrantID uint /* index */; Family string /* 32, index */
    Refresh bool; Scopes []string; ExpiresAt time.Time; RotatedAt *time.Time } // oauth_token
type OAuthKey struct { ID uint; KeyID string; PrivateKey string }      // oauth_key, always row 1
// oidcprovider
const BuiltinMCP = "claoj-mcp"; const ScopeFull = "claoj:full"
func deriveKey(purpose string) [32]byte                 // HKDF-SHA256 (crypto/hkdf) of config.C.App.SecretKey
func loadSigningKey(db *gorm.DB) (*signingKey, error)   // creates row 1 on first use
func seedBuiltin(db *gorm.DB) error                     // insert if missing; never overwrites Enabled
```

`AllowEmail` and `Enabled` have no gorm default tag, so `false` is stored. The built-in app: name `CLAOJ MCP`, no secret, `RedirectURIs: ["http://127.0.0.1/callback"]`, enabled.

- [ ] **Step 1: Failing tests** `TestSigningKeyIsKeptAndEncrypted` (two calls give the same `KeyID` and key; the stored text contains neither `PRIVATE KEY` nor the PEM), `TestSigningKeyTwoStartsAtOnce` (8 goroutines get one `KeyID`), `TestSigningKeyIsReplacedWhenTheSecretChanged` (new `SecretKey`: a new key, no error), `TestSeedBuiltinKeepsTheSwitch` (seed, set `Enabled=false`, seed: still false).
- [ ] **Step 2:** `cd claoj && go test ./oidcprovider/ ./models/` → FAIL (package missing).
- [ ] **Step 3:** `go get github.com/zitadel/oidc/v3@v3.50.0`; write the models, add all four to `V2OwnedModels`, write `keys.go`. RSA 2048, PKCS#8, AES-GCM under `deriveKey("oauth signing key")`. A losing concurrent insert reads the winner's row.
- [ ] **Step 4:** the same command → PASS. **Step 5:** commit `feat(oauth): tables, signing key and the built-in MCP app`.

### Task 2: Storage for the library

**Files:** Create `claoj/oidcprovider/storage.go`, `client.go`, `authrequest.go`, `tokens.go`, `storage_test.go`.

**Interfaces — produces:**

```go
type Storage struct { db *gorm.DB; redis *redis.Client; key *signingKey; now func() time.Time }  // op.Storage
func (s *Storage) Approve(ctx, requestID string, userID uint) (*authRequest, error) // upserts the grant (union of scopes), marks done
func (s *Storage) Take(ctx, requestID string) (*authRequest, error)                 // for Cancel: removes it
func (s *Storage) TokenUser(ctx, tokenID string) (user models.AuthUser, full bool, err error)
func DeleteGrants(db *gorm.DB, where string, args ...any) error                     // the grants and their tokens, one transaction
```

Rules that the interface does not show:

- `CreateAuthRequest` refuses, with the matching `oidc.Err…` so the app is told: challenge missing or method not `S256`; `prompt=none` (`login_required`); `max_age` or `prompt=login` (`invalid_request`, "not supported"); a response mode other than empty or `query`. It drops `email` unless `AllowEmail`, `claoj:full` and `offline_access` unless the app is `BuiltinMCP`, and requires `openid`.
- Client: `BuiltinMCP` is native, auth method none, grants code+refresh. Others are web, `basic`, grant code only. A disabled app is "not found". `AuthorizeClientIDSecret` compares hashes in constant time and always fails for an app without a secret.
- Redis: `oauth:req:<id>` (15 min), `oauth:code:<sha>` (1 min), `oauth:used:<sha>` → grant id (10 min). `SaveAuthCode` moves the request to the code key with GETDEL, so a second Allow fails. `AuthRequestByCode` is one Lua script: take the code and write `used`, or return the grant of `used`; in the second case delete that grant and answer `invalid_grant`. A code that only expired deletes nothing.
- Creating tokens runs in a transaction that locks the grant row (`clause.Locking{Strength: "UPDATE"}`) and fails when it is gone, so Remove and a refresh cannot cross. It also deletes that grant's expired rows and sets `last_used`.
- `family` is one sign-in: revoke, and a refresh token used again more than 60 s after `RotatedAt`, delete the family, not the other computers' sign-ins. Within 60 s a second pair is issued.
- `TokenRequestByRefreshToken`, `TokenUser` and userinfo check: hash found, not expired, right kind, app enabled, `is_active`.
- Subject is `auth_user.id` as text. Claims: `profile` → `preferred_username` (username) and `name` (the display name the site shows, else username); `email` → `email` and `email_verified: true`, only when the app still has `AllowEmail`. `GetAuthTime` is zero (we do not know it).
- `GetKeyByIDAndClientID` always fails, which closes the JWT grant and JWT app sign-in.

- [ ] **Step 1: Failing tests**, on sqlite and miniredis, one per rule above. The ones that must exist by name: `TestOnlyS256`, `TestScopesAreCutToTheApp`, `TestCodeWorksOnceAndReplayEndsTheGrant`, `TestExpiredCodeEndsNothing`, `TestRefreshGraceAndReuse` (59 s: works; 61 s: family gone, a second family of the same grant still works), `TestTokensDieWith` (table: app off, user inactive, grant deleted, expired), `TestEmptyTokenIDIsRefused`, `TestNoSecretNeverAuthenticates`, `TestNothingStoredInClear` (dump all rows and Redis values; no issued code, token or secret appears), `TestCreateAfterRemoveFails`.
- [ ] **Step 2:** `go test ./oidcprovider/` → FAIL. **Step 3:** implement. **Step 4:** same with `-race` → PASS. **Step 5:** commit `feat(oauth): storage with one-time codes and rotating tokens`.

### Task 3: Endpoints

**Files:** Create `claoj/oidcprovider/provider.go`, `handlers.go`, `flow_test.go`. Modify `claoj/api/router.go`, `claoj/main.go`, `docs/openapi/openapi.yaml`, `claoj-mcp/openapi.yaml`, `claoj-mcp/policy.go` and its test (block `/api/oauth`, `/api/admin/oauth-apps`).

**Interfaces — produces:**

```go
func Init(db *gorm.DB, redis *redis.Client) error  // main.go, after cache.Connect; an error is logged, the site still starts
func Mount(api *gin.RouterGroup)                   // public routes; 503 until Init succeeded
func GetRequest(c *gin.Context)                    // GET  /api/oauth/requests/:id
func AnswerRequest(c *gin.Context)                 // POST /api/oauth/requests/:id   {"allow": bool} → {"redirect_url": "..."}
```

`GetRequest` → `{"app":{"id","name","website"}, "return_host":"quiz.example.com", "scopes":["openid","profile"], "email":"…" (only with the email scope), "full": bool, "needs_consent": bool}`; 404 for an unknown or finished request. `needs_consent` is false only when a grant covers all scopes, the app is not `BuiltinMCP`, and the app did not send `prompt=consent`.

- Issuer `<SITE_URL>/api/oauth`, library mounted with `http.StripPrefix`; `op.WithAllowInsecure()` only when `SITE_URL` starts with `http://localhost` or `http://127.0.0.1`; `op.WithCrypto(op.NewAES256GCMCrypto(deriveKey("oauth token"), "1"))`; `op.WithCORSOptions(nil)`. `LoginURL(id)` = `<SITE_URL>/oauth/authorize?request=<id>`.
- Mounted, before the session and CSRF middleware: `GET /oauth/.well-known/openid-configuration`, `GET /oauth/authorize`, `POST /oauth/token`, `GET /oauth/userinfo`, `POST /oauth/revoke`, `GET /oauth/keys`. Library paths are renamed with `op.WithCustom…Endpoint` to match. Nothing else.
- Discovery is `op.CreateDiscoveryConfig` with introspection, end session and device endpoints empty, response type `code`, grants `authorization_code` and `refresh_token`, scopes `openid profile email`.
- `/oauth/requests/:id` sits in the `protected` group. `AnswerRequest` refuses `via_api_token` and a non-zero `impersonator_id` with 403. Allow uses `op.BuildAuthResponseCallbackURL`, Cancel `op.TryErrorRedirect` with `oidc.ErrAccessDenied()`.
- Limits through `ratelimit.Repository`, per `ClientIP`: authorize 300 a minute, token 600 a minute (one school, or one site's server, shares one address).

- [ ] **Step 1: Failing tests** through `api.NewRouter()` and `httptest.Server`: `TestWholeSignIn` (the library's own client package `pkg/client/rp` with PKCE and a secret: discovery, code, ID token verified, userinfo has exactly `sub`, `preferred_username`, `name`), `TestMCPSignIn` (public app, return address `http://127.0.0.1:<any port>/callback`, gets a refresh token and uses it), `TestCallbackRouteIsNotMounted` (404 after Allow, for a caller who knows the id), `TestAllowNeedsABrowserSession` (table: guest 401, API key 403, impersonating 403, no CSRF 403), `TestSecondAllowFails`, `TestCancel` (`error=access_denied` and the app's `state`), `TestBadAppOrReturnAddressNeverRedirects` (400, no `Location`), `TestTokenInURLIsRefused`, `TestClosedDoors` (JWT, client credentials, device and exchange grants → `unsupported_grant_type` or an error, introspection → 404), `TestSchoolBehindOneAddress` (200 sign-ins, none 429), `TestNoSiteURL` (503 there, `/api/problems` route unaffected).
- [ ] **Step 2:** `go test ./oidcprovider/ ./api/` → FAIL. **Step 3:** implement, document the routes, copy the spec. **Step 4:** the same plus `cd ../claoj-mcp && go test ./...` → PASS. **Step 5:** commit `feat(oauth): sign-in endpoints`.

### Task 4: Using the token on the API, and ending access

**Files:** Modify `claoj/auth/middleware.go`, `claoj/auth/restriction.go`, `claoj/api/v2/admin_users_roles.go` (`AdminUserUpdate`), `claoj/main.go`. Create `claoj/auth/oauth_token.go`, `oauth_token_test.go`, `claoj/oidcprovider/sessions.go`, `sessions_test.go`.

**Interfaces — produces:**

```go
// auth: set by oidcprovider.Init (auth cannot import it)
var OAuthToken func(ctx context.Context, token string) (user models.AuthUser, full, ok bool)
// oidcprovider: every place that ends a user's sessions then ends app access too
func EndingStore(s tokenstore.Store, db *gorm.DB) tokenstore.Store
```

- An OAuth token has five dot-separated parts; a session token has three. Both middlewares use one helper: unknown → 401 (required) or guest (optional), not `full` → 403, refused route → 403 `{"error":"this action needs you to sign in on the site"}`. A good one sets the same values as an API key, `via_api_token` included, plus `via_oauth`.
- Refused by `c.FullPath()`: everything under `/api/auth/`, `/api/oauth/`, `/api/user/api-token`, `/api/admin/impersonate`, `/api/admin/oauth-apps`. So that a stolen token of an admin cannot take an account over, also what the MCP already refuses on its side: `/api/admin/user/:id/password`, `/security`, and writes to `/groups`, `/permissions`, `/api/admin/group…`; and `AdminUserUpdate`/`AdminUserCreate` refuse `email`, `is_staff`, `is_superuser` when `via_oauth`.
- `EndingStore` wraps `RevokeAllForUser` only. That one method is already called by password change and reset, sign out everywhere, account deletion, permanent restriction, and the admin's account changes.
- `timedFullAllowed` gains `/oauth/grants/:id`, so a restricted user can still remove an app.

- [ ] **Step 1: Failing tests** `TestOAuthTokenActsAsTheUser`, `TestOAuthTokenCannotSubmitInALiveContest`, `TestProfileTokenIsRefusedByTheAPI` (required and optional routes), `TestOAuthTokenRefusedRoutes` (walks `router.Routes()`: every route under the listed prefixes gives 403, `GET /api/user/me` gives 200), `TestAdminTokenCannotChangeEmailOrRights`, `TestDeactivatedUserIsOutAtOnce`, `TestEveryWayAccessEnds` (table over the five real handlers: afterwards refresh and access both fail, and the API key still works where it does today).
- [ ] **Step 2:** `go test ./auth/ ./oidcprovider/ ./api/...` → FAIL. **Step 3:** implement. **Step 4:** `go test ./...` → PASS. **Step 5:** commit `feat(oauth): app access to the API, and every way it ends`.

### Task 5: App management and connected apps (API)

**Files:** Create `claoj/api/v2/admin_oauth_apps.go`, `oauth_grants.go`, and a test for each. Modify `router.go`, both OpenAPI files.

- `GET|POST /api/admin/oauth-apps`, `PATCH|DELETE /api/admin/oauth-apps/:id`, `POST /api/admin/oauth-apps/:id/secret`, in the `admin` group (CSRF and audit log), each checking `auth.GetAccess(c).IsSuperuser`.
- `GET /api/oauth/grants` → `{"data":[{"id","app":{"name","website"},"scopes","created_at","last_used"}]}` and `DELETE /api/oauth/grants/:id` (own grants only, else 404), in `protected`.
- App fields: `name` 1–100, `website` an http(s) URL, `redirect_uris` 1–10, `allow_email`, `enabled`. A return address is absolute, has no fragment, no user part and no `*`, and uses `https`, or `http` on `localhost`, `127.0.0.1` or `[::1]`. The id is 16 random bytes and the secret 32, in hex; create and new secret return `"secret"` once, no other answer has it.
- Turning off and deleting call `DeleteGrants`. The built-in app can only be switched on or off (anything else 400).

- [ ] **Step 1: Failing tests** `TestOnlySuperusersManageApps` (staff 403, for each route), `TestReturnAddressRules` (table), `TestSecretIsShownOnce`, `TestNewSecretReplacesTheOld`, `TestTurningOffEndsAccess`, `TestBuiltinAppCannotBeEdited`, `TestUserRemovesOnlyTheirOwn`.
- [ ] **Step 2–4:** `go test ./api/...` FAIL → implement → PASS. **Step 5:** commit `feat(oauth): manage apps and connected apps`.

### Task 6: The Allow page

**Files:** Create `claoj-web/src/app/[locale]/oauth/authorize/page.tsx`, `claoj-web/src/__tests__/app/oauth-authorize.test.tsx`. Modify `src/lib/loginRequired.ts` and its test, `next.config.ts`, both language files.

- `/oauth/authorize` joins `LOGIN_REQUIRED`, so a guest signs in and returns with `?request=` intact.
- `next.config.ts` `headers()` for `/oauth/authorize` and `/:locale/oauth/authorize`: `Content-Security-Policy: frame-ancestors 'none'`, `X-Frame-Options: DENY`, `Referrer-Policy: no-referrer`.
- The page shows the design's text: app name and `return_host`, what it sees, what it does not get, the account in use, Cancel and Allow. With `full` it shows the warning instead: "This program can do everything you can do on CLAOJ. Allow only if you just started it yourself." With `needs_consent: false` it posts at once. All calls go through `lib/api` (CSRF and session refresh). After the answer: `window.location.replace(redirect_url)`.
- Unknown or finished request: "This sign-in link is no longer valid. Go back to the app and try again." No automatic retry.

- [ ] **Step 1: Failing tests:** profile text, full-access warning, email line, posts once on a double click, no page when consent is not needed, expired link, Cancel sends `allow:false`; `requiresLogin('/vi/oauth/authorize')` is true and `/oauth/callback/google` false.
- [ ] **Step 2–4:** `npx jest oauth-authorize loginRequired` FAIL → implement → PASS, then `npm run i18n:check && npm run i18n:usage && npm run ui:check && npx tsc --noEmit && npx eslint src`. **Step 5:** commit `feat(web): the Allow page`.

### Task 7: Connected apps tab and admin page

**Files:** Create `claoj-web/src/components/settings/ConnectedAppsSettingsTab.tsx`, `claoj-web/src/app/[locale]/admin/oauth-apps/page.tsx`, a test for each. Modify `settings/page.tsx` (tab `connected-apps`), `AdminShell.tsx` (link only for `is_admin`), both language files.

- Settings tab: name, website, what it can see, allowed on, last used, Remove with `useConfirm`. Empty state: "No app uses your CLAOJ account."
- Admin page: follow `admin/redirects/page.tsx`. List, create and edit form, on/off, new secret and delete with a confirmation that says what stops working. The secret appears once with a Copy button and "You won't see it again." Return addresses are one per line. The built-in app shows only its switch.

- [ ] **Step 1: Failing tests:** remove calls the API after confirming; the secret is gone after closing; the server's error text is shown; the built-in row has no edit or delete.
- [ ] **Step 2–4:** the Task 6 commands for these tests, then the whole `npx jest` → PASS. **Step 5:** commit `feat(web): connected apps and app management`.

### Task 8: MCP sign-in

**Files:** Create `claoj-mcp/signin.go`, `signin_store.go`, `browser.go`, `signin_test.go`. Modify `config.go`, `client.go`, `main.go`, `tools_general.go`, `README.md`, `go.mod` and the existing tests that expect `CLAOJ_TOKEN` to be required or count nine tools.

**Interfaces — produces:**

```go
type tokenSource interface { Token(ctx context.Context) (string, error) }  // apiKey | *savedSignIn
type savedSignIn struct { base *url.URL; path string; http *http.Client; now func() time.Time }
func (s *savedSignIn) Start(openBrowser func(string) error) (signInURL string, done <-chan error, err error)
func (s *savedSignIn) Logout(ctx context.Context) error
func (c *Client) redact(s string) string   // now covers every token the process has held
```

- `CLAOJ_TOKEN` set: exactly today's behaviour. Unset: `savedSignIn`. No file: `not signed in to CLAOJ: use the sign_in tool, run "claoj-mcp login", or set CLAOJ_TOKEN`.
- File `~/.claoj-mcp/<host>[_<port>].json` (`access_token`, `refresh_token`, `expires_at`), folder 0700, file 0600, written to a temporary file and renamed.
- `Token` refreshes when less than 60 seconds are left: take `<file>.lock` (`O_EXCL`; older than 30 s is stale and removed; wait at most 30 s), read the file again, refresh only if it is still old. `invalid_grant` deletes the file and says to sign in again; a network error keeps it.
- Sign-in: `x/oauth2` with S256, a random `state`, scopes `openid claoj:full offline_access`, `127.0.0.1:0`, path `/callback`, 10 minutes. A wrong `state` is ignored and waiting continues. The browser page says only that it worked or did not.
- `sign_in` returns the URL at once and finishes in the background, because MCP clients stop waiting after about a minute. A second call while one is open returns the same URL. With `CLAOJ_TOKEN` set it says so and does nothing.
- `claoj-mcp login` and `logout` are the only arguments; anything else prints the usage and exits 2. `logout` deletes the file even when CLAOJ cannot be reached, and says so.
- A 401 on a write is reported, never repeated.
- README: both ways to sign in, where the file is, and that a program run by `generate_tests` runs as you and could read it.

- [ ] **Step 1: Failing tests** against a fake provider in `httptest`: `TestAPIKeyWins`, `TestStartsWithoutAnySignIn` (tools listed; `read` gives the message), `TestSignInTool`, `TestWrongStateIsIgnored`, `TestRefreshOnceForTwoProcesses` (two `savedSignIn` on one file: one refresh request), `TestStaleLock`, `TestNetworkErrorKeepsTheSignIn`, `TestRemovedAccessAsksToSignIn`, `TestWriteIsNotRepeatedAfter401`, `TestTokensNeverInAnswers` (old and new, access and refresh), `TestLogout`, `TestOneFilePerSite`, `TestFileMode` (Unix).
- [ ] **Step 2–4:** `go test ./...` on Windows and `docker exec -w /src/claoj-mcp claoj-mcp-gotest go test -race ./...`, at the same time: FAIL → implement → PASS. **Step 5:** commit `feat(mcp): sign in with the browser`.

### Task 9: Docs and a real run on this computer

**Files:** Create `docs/sign-in-with-claoj.md`. Modify `docs/deployment.md`.

- [ ] **Step 1:** Write the guide for another site: register the app, the discovery address, scopes and claims, "PKCE S256 is required", a complete example with one common library, and "use `sub`, not the username, as the user's identity".
- [ ] **Step 2:** Run backend, web, MariaDB and Redis locally in Docker with test accounts. In the built-in browser: a guest signs in from the guide's example site, allows, comes back; second time no question; Remove; then it asks again. Then `claoj-mcp login`, a read, a change on a local problem, logout. English and Vietnamese, phone width too.
- [ ] **Step 3:** Run all suites (backend, web, MCP on both systems). Commit `docs: how to add Sign in with CLAOJ`.
- [ ] **Step 4:** Final review of the whole branch by a fresh reviewer on the most capable model, with this plan and the spec. Fix what is real.

## After the plan (each needs the user)

Merge and deploy; check the production firewall lets a server reach `/api/oauth/token`; MCP release; register the first other site.
