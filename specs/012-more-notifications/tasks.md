# Tasks: More Notifications

## Foundation

- [ ] T001 Tables, kinds and preferences in claoj/models/notification_kind.go, site_update.go, notification.go, v2_owned.go (FR-010, FR-012)
- [ ] T002 Delivery in batches, once only, in claoj/announce/deliver.go (FR-004, FR-009)
- [ ] T003 Access, current names, 30 days in claoj/api/v2/notification.go (FR-005, FR-008)
- [ ] T004 The sweep with its silent first run in claoj/announce/sweep.go, started in claoj/main.go (FR-007)

## US1 Results

- [ ] T005 [US1] Ratings in claoj/jobs/rating.go with tests
- [ ] T006 [US1] Changed scores in claoj/announce/score.go, noted in bridge/handler.go and service/submission/delete.go, with tests

## US2 Contests

- [ ] T007 [US2] New rated contests, contests of organizations, reminders in claoj/announce/sweep.go with tests
- [ ] T008 [US2] Moved and cancelled in claoj/announce/moved.go; hidden contests do not start in claoj/jobs/contest_start.go; with tests

## US3 Posts, replies, updates

- [ ] T009 [US3] Official posts and posts of organizations in claoj/announce/sweep.go with tests
- [ ] T010 [US3] Replies and comments on posts in claoj/announce/thread.go, called in claoj/api/v2/comment.go and admin_comment.go, with tests (FR-006)
- [ ] T011 [US3] "What's new" in claoj/api/v2/site_update.go with tests (FR-014 to FR-016)
- [ ] T012 [US3] claoj-web/src/app/[locale]/updates/ and admin/updates/, links in the footer and the admin menu

## US4, US5

- [ ] T013 [US4] Reminder of an invitation in claoj/announce/sweep.go with tests
- [ ] T014 [US5] Settings in groups in claoj-web/src/components/settings/NotificationSettingsTab.tsx (FR-010, FR-011)

## Finish

- [ ] T015 Texts of the notifications, register and answer in the bell and on /notifications, anchors of comments (FR-002, FR-003)
- [ ] T016 docs/openapi/openapi.yaml, docs/database.md
- [ ] T017 Web tests, all tests on both databases, quickstart in a browser
- [ ] T018 Reviews, screenshots, pull request on top of pull request 9
