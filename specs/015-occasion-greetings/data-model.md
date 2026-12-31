# Data Model: Occasion Greetings on Accepted Submissions

One more field in the config stored under `site_theme` in `judge_miscconfig`:

```json
{ "mode": "schedule", "theme": "default", "schedule": [], "english": [],
  "greetings": { "tet": { "vi": "Năm mới an khang!", "en": "" } } }
```

| In the stored value | Meaning |
|---|---|
| no `greetings`, theme or language missing | the default |
| text | changed |
| `""` | emptied: no greeting in that language |
| not a text, too long, line break, unknown theme or language | ignored, so the default |

**Rules when saving**: known theme; language `vi` or `en`; trimmed; at most 40 characters; no control characters or line breaks. What equals the default is not stored. No `greetings` in the request keeps the stored ones; a theme or language missing in it goes back to the default.

An older version of the API ignores the field, and drops it if it saves.
