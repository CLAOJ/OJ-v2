# API

**`GET /api/me/organizations/pending`** (signed in; `private, no-store`)

```json
{
  "invitations": [{"organization": {"id": 4, "name": "…", "slug": "…"}, "invited_by": "…", "sent_at": "…", "expires_at": "…"}],
  "requests": ["SuggestionRow"],
  "join_requests": [{"organization": {"id": 5, "name": "…", "slug": "…"}, "sent_at": "…"}],
  "earlier": ["SuggestionRow"]
}
```

Invitations: the first to expire first. Requests: those that need changes first, then newest first. The others: newest first.

**`GET /api/me/badges`**: adds `invitations` and `organization_requests` (unread answers to the caller's requests to create an organization). Both are part of `total`; the latter no longer counts in `suggestions`.

**`GET /api/suggestions`**: `organizations=false` leaves out organization requests. Those that need changes come first in any case.

**`GET /api/organization/{id}/requests`**: adds `counts`: `{"P": 3, "ignored": 2, "A": 4, "R": 1, "log": 5}`.
