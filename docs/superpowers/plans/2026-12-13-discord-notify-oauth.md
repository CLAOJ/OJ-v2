# Discord Ticket Notifications and Working OAuth (Google, GitHub, Discord) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:**
1. Post new tickets, and replies from a ticket's creator, to a Discord webhook set in env.
2. Make sign-in and account linking work end to end for Google, GitHub and the new Discord provider.

**Architecture:**
- **Webhook:** a small `notify` package in the Go API sends the webhook in a goroutine. It does nothing when the env var is empty.
- **OAuth backend:** the existing flow (`claoj/oauth`, `claoj/api/v2/auth/oauth*.go`) is half-built:
  - nothing handles the provider's redirect on the web side;
  - the start endpoint returns JSON while the web navigates to it;
  - the state cookie path doesn't match the browser's `/api/auth/...` path;
  - unverified emails are matched to existing accounts;
  - there is no "link to the logged-in account" mode.

  Tasks 2–3 fix the backend and add Discord.
- **Web:** Task 4 adds the callback page, a Discord button, and a Settings tab that lists linked accounts with Connect and Unlink.

**Tech Stack:** Go (Gin, GORM, viper config), Next.js 16 / React 19, next-intl (en/vi), React Query v5, jest.

**Spec:** user request on 2026-12-13, with these answers:
- webhook events are "new tickets + user replies";
- scope is "fix flow for all three providers";
- the user adds the secrets to `/root/claoj-v2/v2.prod.env` themselves.

## Global Constraints

- Work in `F:/Coding/CLAOJ/OJ-v2`, branch `feat/discord-oauth`. No worktrees. Do not touch `OJ/` (v1).
- **Env names (exact):**
  - `DISCORD_TICKET_WEBHOOK_URL`
  - `OAUTH_DISCORD_CLIENT_ID`, `OAUTH_DISCORD_CLIENT_SECRET`, `OAUTH_DISCORD_REDIRECT_URL`, `OAUTH_DISCORD_ENABLED`
  - also bind `DISCORD_CLIENT_ID`, `DISCORD_CLIENT_SECRET`, `DISCORD_REDIRECT_URL`, plus the `CLAOJ_` forms, like the Google and GitHub entries.
- **Redirect URL:** a provider whose redirect URL is empty uses `<SITE_URL>/oauth/callback/<provider>` (`config.C.App.SiteFullURL` or whatever field `SITE_URL` binds to, with the trailing slash trimmed).
- **Default scopes when none are configured:**
  - google: `openid email profile`
  - github: `read:user user:email`
  - discord: `identify email`
- **Mentions off:** webhook payloads always carry `"allowed_mentions": {"parse": []}`, because ticket titles and bodies are user text.
- **Never block or fail the HTTP request on the webhook.** Send it in a goroutine with a 5 s timeout and log failures.
- **Email matching:** an OAuth email is used to match or create an account only when the provider says it is verified.
- **Go:** run `go test ./...` from `claoj/` and `go vet ./...` on the changed packages.
- **Web:** run `npx jest <files>`, `npx tsc --noEmit`, `npx eslint <changed>` and `node scripts/check-i18n.mjs` from `claoj-web/`.
- **i18n:** every new UI string goes in both `en.json` and `vi.json`, in natural Vietnamese.
- One commit per task, written with a heredoc (`git commit -F - <<'EOF'`). Never push.

## Review Focus

1. **Discord user without a verified email:** sign-in must be refused with a clear message. It must never attach to an existing account with that email.
2. **Provider account already linked to user B, connected from user A's Settings:** refuse with "this account is already linked to another user" and change nothing.
3. **Unlinking the only way to sign in** (no password, one link): refuse.
4. **Webhook URL unset, or Discord down or slow:** ticket create and reply still answer at once and succeed.
5. **A ticket body with `@everyone`, or 5000 characters:** must not ping anyone. The message is cut to fit Discord's limits.

---

### Task 1: Discord webhook for new tickets and creator replies

**Files:**
- Create: `claoj/notify/discord.go`, `claoj/notify/discord_test.go`
- Modify: `claoj/config/config.go` (add `Notify` section, default `""`, bind `DISCORD_TICKET_WEBHOOK_URL`, `CLAOJ_DISCORD_TICKET_WEBHOOK_URL`)
- Modify: `claoj/api/v2/ticket.go` (`TicketCreate`, after the transaction commits), `claoj/api/v2/ticket_reply.go` (`TicketReply`, after the message is saved)

**Interfaces:**
- `config.C.Notify.DiscordTicketWebhook string` (mapstructure `notify.discord_ticket_webhook`)
- `type TicketEvent struct { Kind string /* "new" | "reply" */; TicketID uint; Title, Author, Body string }`
- `func NotifyTicket(ev TicketEvent)`: returns at once. It does nothing if the URL is empty; otherwise `go postTicket(...)` and logs any error.
- `func postTicket(ctx context.Context, webhookURL, siteURL string, ev TicketEvent) error`: synchronous, so tests can call it.

**Payload:** one embed.
- `title`: "New ticket #<id>: <title>" or "Reply on ticket #<id>: <title>", cut to 256 runes.
- `url`: `<siteURL>/admin/tickets/<id>`.
- `author.name`: `<Author>`.
- `description`: `<Body>`, cut to 1000 runes with "…" added when cut.
- `color`: 0x5865F2 for new tickets, 0x57F287 for replies.
- Also `allowed_mentions: {parse: []}`.

**When to send:**
- `TicketCreate`: send `Kind: "new"` with the creator's username and the first message body.
- `TicketReply`: send `Kind: "reply"` only when the replier is the ticket's creator (`ticket.UserID == profile.ID`).

- [ ] **Step 1: Write failing tests** in `notify/discord_test.go`, using an `httptest.Server` that records the request:
  - `TestPostTicketPayload`: method POST, `Content-Type: application/json`; `embeds[0].url == site+"/admin/tickets/42"`; the title contains "#42"; `allowed_mentions.parse` is an empty array.
  - `TestPostTicketTruncates`: a 5000-rune body becomes a description ≤ 1001 runes that ends with "…"; a 300-rune title becomes ≤ 256 runes.
  - `TestNotifyTicketNoURL`: with the URL empty, `NotifyTicket` makes no request; point the config at the test server URL, set it to "", and check the hit count after 100 ms.
  - `TestPostTicketServerError`: a 500 from the server returns a non-nil error.
- [ ] **Step 2:** `go test ./notify/` → FAIL (package missing).
- [ ] **Step 3:** Implement `notify`, the config entry and the two hooks.
- [ ] **Step 4:** `go test ./notify/ ./api/v2/ ./config/` and `go vet ./notify/` → PASS.
- [ ] **Step 5:** Commit `feat(api): post new tickets and creator replies to a Discord webhook`.

---

### Task 2: OAuth backend: Discord provider, verified email, working start/state

**Files:**
- Modify: `claoj/oauth/oauth.go`, `claoj/oauth/oauth_test.go`
- Modify: `claoj/config/config.go` (Discord block next to GitHub; scope defaults; redirect fallback)
- Modify: `claoj/cookie/cookie.go` (`SetOAuthState`/`ClearOAuthState`)
- Modify: `claoj/api/v2/auth/oauth.go`, `claoj/api/v2/auth/oauth_helpers.go`
- Test: `claoj/api/v2/auth/oauth_flow_test.go` (new), keep `oauth_gate_test.go` and `account_delete_test.go` green

**Interfaces:**
- `oauth.ProviderDiscord Provider = "discord"`; `func IsSupported(p string) bool`.
- `UserInfo` gains `EmailVerified bool`.
- **Provider endpoints are package vars,** so tests can point them at an `httptest.Server`:
  - `var discordAuthBase = "https://discord.com/oauth2/authorize"`
  - `discordTokenURL = "https://discord.com/api/oauth2/token"`
  - `discordUserURL = "https://discord.com/api/users/@me"`
  - Do the same for the Google and GitHub URLs that tests need.
- **Discord user info:**
  - `id` comes from Discord's `id`;
  - `name` is `global_name`, or `username` when that is empty;
  - `email`, and `EmailVerified` from `verified`;
  - the avatar is `https://cdn.discordapp.com/avatars/<id>/<avatar>.png` when `avatar` is set.
  - The token exchange is a form POST with `grant_type=authorization_code`, and the response is JSON.
- **Google:** `EmailVerified` comes from `email_verified`.
- **GitHub:** always read `/user/emails`. Use the primary verified email; `EmailVerified` is true only when one is found.
- `EnabledProviders()` lists google, github and discord.

**Behaviour changes:**
- `OAuthStart` answers `302 Location: <authURL>`. The web navigates to it directly; it was returning JSON before.
- Provider checks use `oauth.IsSupported`.
- **State cookie:** `Path: "/api"` so both `/api/auth/...` and `/api/v2/auth/...` receive it, and `SameSite: Lax`.
- **Unverified email:** in `findOrCreateOAuthUser`, when the link is not found and `!userInfo.EmailVerified`, return `errors.New("email_not_verified")`. The handler answers 400 `{"error":"email_not_verified"}`.
- **Existing account with that email:**
  - Remove the password-in-callback linking. The provider's code is single-use, so a second POST with a password can never succeed.
  - When an account with the verified email exists and has no link yet, answer 409 `{"error":"account_exists","email":...}`. The user signs in normally and connects from Settings (Task 3).
  - Drop `Password` from `OAuthCallbackRequest`.
  - Exception: an OAuth-only account (empty password) with that email still links automatically, as today.

- [ ] **Step 1: Write failing tests:**
  - `oauth_test.go`:
    - `TestDiscordAuthURL`: contains `client_id`, the `redirect_uri`, `response_type=code`, `scope=identify+email` and `state`.
    - `TestDiscordUserInfo` (httptest): `verified:false` → `EmailVerified` false; the name falls back to `username`.
    - `TestRedirectURLFallback`: with `SITE_URL=https://x.test/` and an empty redirect → `https://x.test/oauth/callback/discord`.
    - `TestDefaultScopes`.
  - `oauth_flow_test.go`, using the existing test DB helpers from `oauth_gate_test.go` and provider URLs pointed at an httptest server:
    - `TestOAuthStartRedirects`: 302, and the state cookie has `Path=/api`.
    - `TestCallbackUnverifiedEmailRefused`: 400 `email_not_verified`, and no `oauth_user_link` row is created.
    - `TestCallbackExistingPasswordAccount409`: 409 `account_exists`, and no link row.
    - `TestCallbackLinkedLogsIn`: an existing link → 200 with tokens.
- [ ] **Step 2:** `go test ./oauth/ ./api/v2/auth/` → FAIL.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** `go test ./...` and `go vet ./oauth/ ./api/v2/auth/ ./cookie/` → PASS.
- [ ] **Step 5:** Commit `feat(api): Discord OAuth provider; verified-email matching; redirecting OAuth start`.

---

### Task 3: OAuth backend: link to the signed-in account, list and unlink

**Files:**
- Modify: `claoj/oauth/oauth.go` (state claims), `claoj/api/v2/auth/oauth.go`, `claoj/api/router.go`
- Test: extend `claoj/api/v2/auth/oauth_flow_test.go`

**Interfaces:**
- **State tokens:** `GenerateStateToken(secret string, linkUserID uint) (string, error)` puts `link_uid` in the claims when non-zero. `VerifyStateToken(token, secret string) (linkUserID uint, err error)`.
- **`GET /auth/oauth/:provider?mode=link`:**
  - Route it through `middleware.OptionalAuth()`.
  - With `mode=link` and no signed-in user, answer 302 to `<SITE_URL>/login`. With a signed-in user, the state carries that user id.
- **Callback with `link_uid` in the state:**
  - The current session user must equal `link_uid`, otherwise 403 `{"error":"link_session_mismatch"}`. Apply `OptionalAuth` to the callback route too.
  - The provider account is already linked to another user → 409 `{"error":"provider_account_in_use"}`.
  - This user already has a link for this provider → 409 `{"error":"already_linked"}`.
  - Otherwise create the link (the email need not be verified in this mode, since the user is already signed in) and answer 200 `{"linked":true,"provider":"<p>"}`. No new tokens.
- **`GET /auth/oauth/links`** (protected) → `{"links":[{"provider","email","created_at"}]}` for the current user.
- **`DELETE /auth/oauth/links/:provider`** (protected): 204 on success; 404 if the user has no such link; 409 `{"error":"last_login_method"}` when the user's password is empty and this is their only link.

- [ ] **Step 1: Write failing tests:**
  - `TestLinkModeCreatesLinkForSessionUser`
  - `TestLinkModeProviderAccountInUse409`
  - `TestLinkModeSessionMismatch403`
  - `TestListLinks`
  - `TestUnlink204`
  - `TestUnlinkLastLoginMethod409`
  - `TestLinkModeWithoutSessionRedirectsToLogin`
- [ ] **Step 2:** Run → FAIL.
- [ ] **Step 3:** Implement and register the routes.
- [ ] **Step 4:** `go test ./...` and `go vet` → PASS.
- [ ] **Step 5:** Commit `feat(api): link OAuth accounts to the signed-in user; list and unlink`.

---

### Task 4: Web: OAuth callback page, Discord buttons, linked accounts in Settings

**Files:**
- Create: `claoj-web/src/app/[locale]/oauth/callback/[provider]/page.tsx` (`localePrefix` is `'never'`, so the public path is `/oauth/callback/<provider>`)
- Modify: `claoj-web/src/components/settings/OAuthSettingsTab.tsx`, `src/app/[locale]/login/page.tsx`, `src/app/[locale]/register/page.tsx`
- Modify: `claoj-web/src/components/providers/AuthProvider.tsx` only if the callback needs a way to reload the current user or to start the TOTP step from a `totp_token`. Reuse `checkAuth`/`loginTotp`.
- Modify: `src/i18n/en.json`, `src/i18n/vi.json`
- Test: `claoj-web/__tests__/app/oauthCallback.test.tsx`, `claoj-web/__tests__/components/OAuthSettingsTab.test.tsx`

**Callback page:**
- Reads `code`, `state` and `error` from the URL.
- Sends `api.post('/auth/oauth/<provider>/callback', { code, state })` once (guard against React strict-mode double effects).
- Handles each answer:
  - `linked: true` → toast and `router.replace('/settings')`, opening the connected-accounts tab if settings supports a tab param.
  - Tokens → load the user, then redirect like the login page (`getRedirectUrl`).
  - `requires_totp` → show the same TOTP code step the login page uses, then redirect.
  - 409 `account_exists` → explain: sign in with your password, then connect it in Settings. Link to `/login`.
  - 400 `email_not_verified`, 409 `provider_account_in_use` or `already_linked`, 403 `link_session_mismatch`, a provider `error` param, or any other failure → a translated message and a link back to `/login` (or `/settings` in link mode).

**Settings tab:**
- Fetch `GET /auth/oauth/links`, and show one row per provider that is enabled or already linked.
- A linked row shows "Connected" with the email, and an Unlink button. Unlink uses `useConfirm`, calls `DELETE /auth/oauth/links/<p>`, refetches, and shows `last_login_method` as a translated error.
- An unlinked row has a Connect button that navigates to `<api base>/auth/oauth/<p>?mode=link`.
- Add a Discord row with the Discord mark (inline SVG, background `#5865F2`).

**Login and register pages:** add a Discord button next to GitHub, shown only when `oauthProviders.includes('discord')`.

- [ ] **Step 1: Write failing tests:**
  - `oauthCallback.test.tsx`:
    - tokens → redirect called;
    - `linked:true` → `/settings`;
    - 409 `account_exists` → the en message and a `/login` link;
    - `email_not_verified` → the en message;
    - the POST is made exactly once.
  - `OAuthSettingsTab.test.tsx`:
    - a linked google with an unlinked discord shows "Connected" and a Discord Connect button;
    - confirming Unlink calls DELETE;
    - `last_login_method` shows the en error.
- [ ] **Step 2:** Run → FAIL.
- [ ] **Step 3:** Implement and add the i18n keys.
- [ ] **Step 4:** Run the new tests, full `npx jest`, `npx tsc --noEmit`, eslint on the changed files and `node scripts/check-i18n.mjs` → PASS.
- [ ] **Step 5:** Commit `feat(web): OAuth callback page, Discord sign-in, linked accounts in settings`.
