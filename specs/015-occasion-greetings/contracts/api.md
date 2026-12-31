# API: Occasion Greetings on Accepted Submissions

**`GET /api/site-theme`** gains `greetings`, for the themes named in `theme` and `english_theme` only. `{}` when both are `default`.

```json
{ "theme": "tet", "english_theme": "valentine",
  "greetings": { "tet": { "vi": "Chúc mừng năm mới!", "en": "Happy New Year!" }, "valentine": { "vi": "Valentine vui vẻ!", "en": "Happy Valentine's Day!" } } }
```

**`GET` and `PUT /api/admin/site-theme`** also answer, with every theme and both languages:

- `greetings`: the texts in force, `""` for none
- `default_greetings`

and `greeting_max`, the number of characters a text may have.

**`PUT /api/admin/site-theme`** takes `greetings` ([rules](../data-model.md)). A refusal is 400 with `code: "greeting"`, `rows: []`, and `theme` and `language` of the first bad text. An unknown theme or language, or a value of another type, is `code: "invalid"`. Nothing is stored then.
