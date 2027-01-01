# Tasks: Occasion Greetings on Accepted Submissions

## Foundation

- [X] T001 Defaults, lenient reading, checking and what is stored in claoj/api/v2/site_theme_greetings.go; field in claoj/api/v2/site_theme.go (FR-010 to FR-013, FR-017)
- [X] T002 Greetings in the public and admin answers and the refusal in claoj/api/v2/site_theme.go (FR-001, FR-015, FR-016)
- [X] T003 Tests in claoj/api/v2/site_theme_greetings_test.go and claoj/api/router_site_theme_test.go (FR-019)

## US1 A solved problem gets a greeting

- [X] T004 [US1] Theme of a visitor moved from claoj-web/src/app/[locale]/layout.tsx to claoj-web/src/lib/visitorTheme.ts; `greetingOf` in claoj-web/src/lib/season.ts (FR-004, FR-006)
- [X] T005 [US1] claoj-web/src/components/submission/AcceptedLabel.tsx, used in SubmissionPageContent.tsx and given its texts by page.tsx in claoj-web/src/app/[locale]/submission/[id]; movement in globals.css (FR-001 to FR-003, FR-007, FR-009)

## US2 No theme, no greeting

- [X] T006 [US2] Which label shows, in claoj-web/src/app/[locale]/globals.css (FR-005)
- [X] T007 [US2] Tests of US1 and US2 in claoj-web/src/__tests__/app/submissionGreeting.test.tsx (FR-005 to FR-008, FR-019)

## US3 A greeting is changed

- [X] T008 [US3] claoj-web/src/app/[locale]/admin/site-theme/GreetingFields.tsx in the cards, badge in ThemePreview.tsx, save bar in page.tsx, types in claoj-web/src/lib/adminApi.ts (FR-013 to FR-015)
- [X] T009 [US3] Texts in claoj-web/src/i18n/vi.json and en.json; tests in claoj-web/src/__tests__/app/adminSiteTheme.test.tsx (FR-018, FR-019)

## Finish

- [X] T010 docs/openapi/openapi.yaml
- [X] T011 `scripts/dev.sh test`, quickstart in a browser at 375 and 1280 px, light and dark
- [ ] T012 Reviews, screenshots, pull request

T001 and T002 come first. US2 rests on T005; US3 needs only the foundation. First usable step: US1 with US2.
