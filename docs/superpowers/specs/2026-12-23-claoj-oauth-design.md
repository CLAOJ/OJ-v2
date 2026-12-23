# Sign in with CLAOJ (OAuth) — design

Date: 2026-12-23. Status: approved 2026-12-23.

## Why

Other sites and tools should be able to offer "Sign in with CLAOJ", the way they offer Google or
GitHub. The first one is `claoj-mcp`: a setter clicks Allow in the browser instead of copying an API
key that has the full power of the account and never expires.

## Goals

- CLAOJ is an OpenID Connect provider that ordinary login libraries work with, from one address.
- `claoj-mcp` accepts an API key (as today) or a browser sign-in.
- A user sees which apps can use their account and can remove each one.

## Non-goals

- Signing in *to* CLAOJ with Google, GitHub or Discord. That exists and only needs provider keys.
- Users registering their own apps, access to single parts of the API, a hosted (remote) MCP,
  signing out of CLAOJ from another site. Any of these can come later.

## Approaches

1. **`zitadel/oidc` inside the Go API (chosen).** The library does the protocol; no new service.
   Version 3.50.0 is the one to use: it works with CLAOJ's Go 1.25, and newer ones need 1.26.
2. Our own code on the existing JWT library: less code from others, every mistake is ours.
3. A separate server (Ory Hydra): complete, but one more service to run and back up.

## What a user sees

A site sends the browser to CLAOJ. A guest signs in first, with 2FA or a passkey as usual, and comes
back to this page:

```
  Quiz Site (quiz.example.com) wants to use your CLAOJ account
  It will see:      your username and display name
  It will not get:  your password, or permission to change anything
          [ Cancel ]        [ Allow ]
```

For `claoj-mcp` the page says instead, as a warning: *This program can do everything you can do on
CLAOJ. Allow only if you just started it yourself.* That page is shown every time. Other apps are
asked again only when they want something new.

Settings gets a **Connected apps** tab: name, what it can see, when it was allowed, last use, Remove.

## Access levels

| Scope | Gives | Who may ask |
|---|---|---|
| `openid` (always) | a permanent user number | every app |
| `profile` | username and display name | every app |
| `email` | the e-mail address, shown on the Allow page | apps an admin allowed it for |
| `claoj:full` | the whole API as this user | only the built-in `claoj-mcp` app |

An app without `claoj:full` can only read the user's profile from the sign-in service; the rest of
the API refuses its token.

## Rules for `claoj:full`

- It counts as an API token: no submissions during a live contest the user takes part in.
- The server refuses it for `/api/auth/*`, the API key, connected apps, app management and
  impersonation, and for an admin also for other people's passwords, e-mail, security and rights (what
  the MCP already refuses on its side). A stolen token therefore cannot make itself permanent or take
  over an account.
- The account is checked on every request, so a deactivated user is out at once.

## Apps

Only superusers manage apps, on a new admin page: name, website, return addresses, whether it may ask
for e-mail, on/off, new secret, delete. The secret is shown once and stored hashed. Return addresses
are matched exactly and need `https`, except on localhost. Changes go to the audit log. Turning an app
off or deleting it ends all its access. `claoj-mcp` is created by the server, has no secret, and may
only return to the user's own computer.

## Security decisions

- Only the authorization code flow, with PKCE (S256) required from every app. The library's other
  flows and endpoints (implicit, device, client credentials, JWT, introspection, end session) are off.
- Codes work once and last 1 minute. Using one twice ends the access it gave.
- Access tokens last 1 hour. Only `claoj-mcp` gets a refresh token: it is replaced at each use and
  dies after 30 days without use. An old one used again more than 60 seconds later ends that access.
- Tokens are random, opaque, and stored hashed. The ID token is signed with RS256; the key is made on
  the first start and stored encrypted with a key derived from the server's secret.
- Allow needs a normal browser session and the CSRF token. It is refused while an admin impersonates
  the user, and the page cannot be shown inside another site's frame.
- Access ends when the user removes the app, resets or changes the password, signs out everywhere, is
  permanently fully restricted, is deactivated, or deletes the account.
- Sign-in and token addresses are rate limited. Codes and tokens are never logged.

## The parts

- **API**, new package `claoj/oidcprovider`: the library's storage, and routes under `/api/oauth`.
  The issuer is `<SITE_URL>/api/oauth`, so discovery is at
  `/api/oauth/.well-known/openid-configuration` and nginx needs no change. Fallback domains send the
  user to the main one.
- **Tables** v2 creates itself: `oauth_client`, `oauth_grant` (one user and one app), `oauth_token`
  (belongs to a grant; deleting the grant deletes it), `oauth_key`. Unfinished sign-ins and codes live
  in Redis. The existing `oauth_user_link` is for the opposite direction and is not touched.
- **Token check** in `auth/middleware.go`: a third kind beside session and API key.
- **Web**: the Allow page, the Connected apps tab, the admin page; English and Vietnamese.
- **`claoj-mcp`**:
  - `CLAOJ_TOKEN` wins when it is set. Otherwise the saved sign-in is used.
  - `claoj-mcp login` and a `sign_in` tool open the browser and wait on `127.0.0.1`.
    `claoj-mcp logout` ends the access and deletes the file.
  - Without either, the server still starts, and each tool says how to sign in.
  - The sign-in is kept in `~/.claoj-mcp/`, readable by the user only, one per site address. It is not
    in `%APPDATA%`, because an MCP started by a packaged Windows app gets a private copy of that.
  - Several clients share it, so a refresh takes a lock file and reads the file again first.
  - Both tokens are removed from answers, as the API key is. A program run by `generate_tests` never
    gets a token from us, but it runs as the user and could read this file. The README says so.
  - App management is added to the actions the MCP refuses.
- **Docs**: how to add the button to a site, with an example, and the OpenAPI file.

## Failure behaviour

A bad app or return address shows an error on CLAOJ and never redirects. Cancel returns to the app
with `access_denied`. When a saved sign-in no longer works, the MCP says to sign in again and does not
repeat a write.

## Tests

- A standard OIDC client library completes the whole sign-in against the real handlers.
- Each security decision and each way access ends has a test that fails without it.
- The MCP signs in against a fake provider: refresh, two processes at once, removed access.
- API keys and normal sign-in behave exactly as before.

## Release order

1. API and web, with only `claoj-mcp` registered.
2. Check that the production firewall lets a server and the MCP reach the token address: this is the
   main unknown, because it may treat them as bots.
3. The MCP release. 4. The first other site.

## My calls, to check

Superusers only for apps; the lifetimes above; password changes and "sign out everywhere" also end app
access, though they do not end the API key today; no profile picture in the first version.
