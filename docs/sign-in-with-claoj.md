# Sign in with CLAOJ

How another website lets its users sign in with their CLAOJ account. CLAOJ is a
standard **OpenID Connect** provider, so any OIDC library works: give it the
address below, a client id and a client secret.

## 1. Register the site

A CLAOJ superuser opens **Admin → Sign-in apps → Add app** and fills in:

- **Name** and **Website**: users see the name before they allow it.
- **Return addresses**: where CLAOJ sends the user back, one per line. They are
  compared letter by letter and need `https`, except on `localhost`.
- **May ask for the user's e-mail address**: leave it off unless the site needs it.

The client secret is shown once. Keep it on the site's server, never in a page or
in version control. **New secret** replaces a lost or leaked one at once.

## 2. Settings for the library

| Setting | Value |
|---|---|
| Issuer | `https://claoj.edu.vn/api/oauth` |
| Discovery | `https://claoj.edu.vn/api/oauth/.well-known/openid-configuration` |
| Flow | authorization code, **with PKCE `S256` (required)** |
| Client authentication | `client_secret_basic` or `client_secret_post` |
| Scopes | `openid`, `profile`, and `email` if the app may ask for it |

What the site learns about the user:

| Claim | Scope | Meaning |
|---|---|---|
| `sub` | `openid` | the user's permanent number on CLAOJ |
| `preferred_username` | `profile` | username |
| `name` | `profile` | display name |
| `email` | `email` | e-mail address; CLAOJ does not say that it is verified |

- **Use `sub` as the user's identity, not the username or the e-mail address.**
  Both of those can change, and somebody else can get them later.
- Read `profile` and `email` from the userinfo address, as the example does. The
  ID token does not carry them.
- The access token lasts one hour and only opens userinfo. There is no refresh
  token: start your own session after the sign-in.
- A code works once, for one minute.
- If the user presses Cancel, they come back with `error=access_denied`.
- Users see the site in **Settings → Connected apps** and can remove it there.
  That ends its access to CLAOJ, not the session on your site.

## 3. A complete example

Node.js 20+ with [`openid-client`](https://www.npmjs.com/package/openid-client) 6
(`npm install openid-client`). Save it as `site.mjs`, register
`http://localhost:3391/callback` as a return address, and run it with `CLIENT_ID`
and `CLIENT_SECRET` set.

```js
import { createServer } from 'node:http';
import * as client from 'openid-client';

const claoj = process.env.CLAOJ_ISSUER ?? 'https://claoj.edu.vn/api/oauth';
const returnTo = process.env.RETURN_ADDRESS ?? 'http://localhost:3391/callback';
const config = await client.discovery(
    new URL(claoj), process.env.CLIENT_ID, process.env.CLIENT_SECRET, undefined,
    // Only for a CLAOJ running on your own computer:
    claoj.startsWith('http://localhost') ? { execute: [client.allowInsecureRequests] } : undefined,
);

// One visitor's unfinished sign-in. A real site keeps this in the visitor's session.
let pending;

createServer(async (req, res) => {
    const url = new URL(req.url, returnTo);
    res.setHeader('content-type', 'text/html; charset=utf-8');
    if (url.pathname === '/login') {
        pending = { verifier: client.randomPKCECodeVerifier(), state: client.randomState(), nonce: client.randomNonce() };
        const address = client.buildAuthorizationUrl(config, {
            redirect_uri: returnTo,
            scope: 'openid profile',
            code_challenge: await client.calculatePKCECodeChallenge(pending.verifier),
            code_challenge_method: 'S256',
            state: pending.state,
            nonce: pending.nonce,
        });
        res.writeHead(302, { location: address.href }).end();
    } else if (url.pathname === '/callback' && pending) {
        const { verifier, state, nonce } = pending;
        pending = undefined;
        try {
            const tokens = await client.authorizationCodeGrant(config, url, {
                pkceCodeVerifier: verifier, expectedState: state, expectedNonce: nonce,
            });
            const { sub } = tokens.claims();
            const user = await client.fetchUserInfo(config, tokens.access_token, sub);
            // Find or create your own account by `sub`, then start your own session.
            res.setHeader('content-type', 'text/plain; charset=utf-8'); // names are text, not HTML
            res.end(`Hello ${user.name} (${user.preferred_username}), CLAOJ user ${sub}`);
        } catch (err) {
            // `access_denied`: the user pressed Cancel.
            res.writeHead(400, { 'content-type': 'text/plain; charset=utf-8' }).end(`Sign-in failed: ${err.error ?? err.message}`);
        }
    } else {
        res.end('<a href="/login">Sign in with CLAOJ</a>');
    }
}).listen(3391);
```
