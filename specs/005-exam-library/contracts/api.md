# API: Exam Library

Errors are `{"error": "..."}`, with `"field"` when one input is at fault (`version` for an old version). Lists are `{"data": [...], "total": n}`. Full schemas go to `docs/openapi/openapi.yaml`.

## Public (guest allowed)

### GET /api/exams

Query: `search`, `category` (slug), `year`, `place` (code), `page`, `page_size` (default 20, at most 100).

```json
{
  "data": [{
    "slug": "ts10-dak-lak-2023", "name": "TS10 Đắk Lắk 2023",
    "category": {"slug": "tuyen-sinh-10", "name": "Tuyển sinh 10"},
    "year": 2023, "date": null, "scope": "province",
    "place": {"code": "dak-lak", "name": "Đắk Lắk"},
    "problem_count": 5, "original_count": 5,
    "solved_count": 2, "points_min": 1, "points_max": 3
  }],
  "total": 1, "signed_in": true,
  "categories": [{"slug": "tuyen-sinh-10", "name": "Tuyển sinh 10", "count": 14, "first_year": 2021, "last_year": 2026}],
  "years": [{"year": 2023, "count": 3}],
  "places": [{"code": "tay-ninh", "name": "Tây Ninh", "count": 9, "merged_into": ""}]
}
```

- `problem_count` counts problems the viewer may see; `solved_count` is 0 for a guest.
- Each of the three facets applies the search and the *other* filters. A chosen value is always present, with count 0 if need be.
- An unknown filter value gives an empty list, not an error.

### GET /api/exam/{slug}

The list fields, plus `signed_in`, `duration`, `source`, `note` and

```json
"problems": [{"code": "…", "name": "…", "day": 0, "points": 1, "ac_rate": 40.5, "user_count": 12,
              "is_solved": true, "is_attempted": true, "has_editorial": false}]
```

404 when missing, a draft, or without a visible problem. For a former address the answer has the present `slug`.

### GET /api/exam/{slug}/topics

`{"data": {"<problem code>": [{"slug": "dp", "name": "Quy hoạch động"}]}}`. Same 404.

### GET /api/problem/{code}/exams

`{"data": [{"slug": "…", "name": "…", "problems": [{"code": "…", "name": "…"}]}], "signed_in": true}`

Empty for an unknown or hidden problem, and while the viewer is in a contest that contains it.

### GET /api/sitemap-exams.xml

Published exams that a guest can open. Listed in the sitemap index; `/exams` is in the static one.

## Admin

Signed in, CSRF, audited. **E** = `judge.edit_exam` or `judge.publish_exam`; **P** = `judge.publish_exam`.

| Route | Needs | |
|---|---|---|
| GET /api/admin/exams | E | `{"data": [...], "categories": [{id, slug, name}], "places": [{code, name, merged_into}]}` |
| GET /api/admin/exam/{id} | E | one exam with problem ids; a problem hidden from the caller has empty code and name |
| POST /api/admin/exams | E; P if `is_public` | 201 `{"id": n}` |
| PATCH /api/admin/exam/{id} | E; P if it is or becomes public | whole exam with `version`; 200 `{"version": n}` |
| DELETE /api/admin/exam/{id} | P | |
| POST /api/admin/exam-categories | P | `{name, slug}` |
| PATCH /api/admin/exam-category/{id} | P | `{name, slug}` |
| DELETE /api/admin/exam-category/{id} | P | 409 with the number of exams while in use |
| PUT /api/admin/exam-category-order | P | `{"ids": [...]}`, every category once |
| GET /api/admin/exam-suggestions | E | `{"data": [...], "dismissed": [...], "unmatched": [{problem_id, code, name, group}], "categories", "places"}` |
| POST /api/admin/exam-suggestions/dismiss | E | `{"key": "…"}` |
| POST /api/admin/exam-suggestions/restore | E | `{"key": "…"}` |

Exam body: `name, slug, category_id, year, date, scope, place, duration, source, note, original_count, is_public, version, problems: [{problem_id, day}]`.

Suggestion: `key, name, category_id, year, scope, place, problems: [{problem_id, code, name, day}], exam: null | {id, name, is_public}`. `exam` is set when the problems belong in an existing exam. Confirming is a normal POST or PATCH.

Status codes: 400 invalid field, unknown or hidden problem; 403 permission; 404 no such exam; 409 old version, taken address, category in use.
