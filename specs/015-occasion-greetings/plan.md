# Implementation Plan: Occasion Greetings on Accepted Submissions

**Branch**: `acsfid/occasion-greetings` | **Date**: 2027-01-01 | **Spec**: [spec.md](spec.md)

## Summary

The greetings live in the stored site theme config, which keeps only what differs from the defaults in Go. The public theme endpoint answers those of today's themes; the page of a submission renders both the usual result and the greeting, and the style sheet shows one of them by the same attribute that carries the theme's colours. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: as today; nothing added

**Storage**: MariaDB; one more field in the JSON of the `site_theme` row ([data-model.md](data-model.md)). No SQL.

**Testing**: `go test`, Jest, a browser at 375 and 1280 px

**Performance Goals**: no query more than today; other pages do not grow

**Constraints**: pages in the shared nginx cache and their keys stay as they are; a damaged greeting must not cost the schedule

**Scale/Scope**: 2 API files, about 8 web files

## Constitution Check

| Principle | Result |
|---|---|
| I. Production schema | Complies. Only the value of an existing row changes. |
| II. Two user ids | Not applicable. No user is stored. |
| III. Server decides access | Complies. The routes keep `judge.change_miscconfig` and `judge.view_miscconfig`. Held results are already withheld by the API. |
| IV. One rule, one place | Complies. Defaults and limits are in Go only and sent to the page; the theme shown comes from `themeOn` and `visitorSeason`. |
| V. Tests | Complies. FR-005 to FR-008 and FR-011 to FR-015. No model or SQL changes, so MariaDB adds nothing; a real judge is used for the arriving result. |
| VI. API contract | Complies. Responses only gain fields, a request without the new field works as before; openapi.yaml follows. |
| VII. Languages, phones | Complies. Both languages, 16 px inputs, light and dark. |

No exceptions. Checked again after the design: unchanged.

## Project Structure

```text
claoj/api/v2/site_theme_greetings.go         defaults, reading, checking (new)
claoj/api/v2/site_theme.go                   field, answers, refusal
claoj-web/src/lib/season.ts                  greeting of a season and language
claoj-web/src/lib/visitorTheme.ts            theme of a visitor, moved out of the layout (new)
claoj-web/src/components/submission/AcceptedLabel.tsx   both labels (new)
claoj-web/src/app/[locale]/globals.css       which label shows, the movement
claoj-web/src/app/[locale]/submission/[id]/  page and content
claoj-web/src/app/[locale]/admin/site-theme/ GreetingFields.tsx (new), page.tsx, ThemePreview.tsx
docs/openapi/openapi.yaml
```
