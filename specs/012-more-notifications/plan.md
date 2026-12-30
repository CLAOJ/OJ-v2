# Implementation Plan: More Notifications

**Branch**: `acsfid/more-notifications` (on pull request 9) | **Date**: 2026-12-30 | **Spec**: [spec.md](spec.md)

## Summary

A sweep runs every minute, compares contests, posts, "What's new" entries and invitations with what was already told, and sends in batches. Nothing waits for it. Ratings are told in the transaction that writes them, replies when they are posted. What a notification is about is stored beside it, so that lists leave out what the reader may no longer open. Reasons are in [research.md](research.md).

## Technical Context

**Language/Version**: Go 1.25 (API), TypeScript with Next.js 16 (web)

**Primary Dependencies**: as today; nothing added

**Storage**: MariaDB; five new tables and eleven new columns of `notification_preference`, all owned by v2 ([data-model.md](data-model.md))

**Testing**: `go test` on SQLite and MariaDB, Jest, a browser at 375 and 1280 px

**Performance Goals**: publishing costs nothing extra; batches of 1,000 people; one more indexed query per count of unread notifications

**Constraints**: several API replicas may run the sweep at once; a crash in the middle neither loses nor repeats

**Scale/Scope**: 50,000 accounts; one new Go package, about 10 changed API files, about 12 web files

## Constitution Check

| Principle | Result |
|---|---|
| I. Production schema | No v1 table changes. New tables are in `V2OwnedModels`. |
| II. Two user ids | Notifications and preferences by `auth_user.id`, everything else by `judge_profile.id`. |
| III. Server decides access | Recipients are chosen by SQL at the time of the event; lists and counts leave out what became hidden. |
| IV. One rule, one place | Visibility comes from `VisibleContestFilterFor` and `commentPageVisible`. |
| V. Tests | For each kind: who, who not, repeated, switched off. |
| VI. API contract | `openapi.yaml` follows; responses only gain fields. |
| VII. Languages, phones | Both languages, 40 px targets, light and dark. |

## Project Structure

```text
claoj/models/notification_kind.go, site_update.go   tables, kinds (new)
claoj/announce/                sweep, delivery, moved contests, scores, replies (new)
claoj/jobs/rating.go           tells ratings
claoj/jobs/contest_start.go    does not start hidden contests
claoj/bridge/handler.go, service/submission/delete.go   remember a score before it changes
claoj/api/v2/notification.go   preferences, hidden and current content
claoj/api/v2/site_update.go    "What's new" (new)
claoj/api/v2/comment.go, admin_comment.go   replies
claoj-web/src/components/settings/, notifications/, comments
claoj-web/src/app/[locale]/updates/, admin/updates/ (new)
```
