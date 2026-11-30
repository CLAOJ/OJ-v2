# SEO Post-Cutover Fixes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make the 354 v1 editorial URLs indexable again (server-rendered, in the sitemap), encode non-ASCII sitemap URLs, and replace misleading/relative structured data and English problem descriptions on claoj.edu.vn.

**Architecture:** Backend adds `sitemap-editorials.xml` and percent-encodes path segments in every sitemap `<loc>`. The editorial page becomes a server component that fetches anonymously with the existing `fetchPublic`/`notFoundForGuest` helpers and passes `initial` data to the current client component (same pattern as `problem/[code]/page.tsx` → `ProblemPageContent initial=`). JSON-LD builders become pure functions on `SITE_URL`; problems switch from `SoftwareApplication` to `LearningResource`.

**Tech Stack:** Go + gin + gorm (sqlite tests, testify `require`); Next.js 16 app router + next-intl, jest.

**Spec:** Post-cutover check of claoj.edu.vn on 2026-11-30 (this session):
- Editorial page server HTML has 74 words of site chrome and no content.
- The title is "Lời giải farm" (code only); v1 used "Hướng dẫn giải của <name>".
- Editorials are missing from the sitemap (v1 listed 354).
- `/post/96-khởinghiệp` appears unencoded in the sitemap.
- Problem JSON-LD is `SoftwareApplication` with an `AggregateRating` built from the AC rate. Author URLs are relative (`/user/x`) because they use `window.location.origin` during SSR.
- Problem meta description is "1.5 points | 68% AC rate".
- WebSite `inLanguage` is `en-US`.

## Global Constraints

- Public URL shapes: `/problem/<code>/editorial`, `/problem/<code>`, `/user/<username>`, `/post/<id>-<slug>`, `/contest/<key>`.
- Base URL: backend `getBaseURL(c)` / `siteBase()` only; web `SITE_URL` from `@/lib/seo` only. No `window.location` in any JSON-LD.
- Editorial visibility = existing `publicEditorialCondition` (`claoj/api/v2/problem.go`: `is_public = 1 AND publish_on <= ?`) **and** the problem is `is_public = true AND is_organization_private = false`.
- i18n: every new key exists in both `claoj-web/src/i18n/vi.json` and `en.json` (`npm run i18n:check` passes).
- No new dependencies. Branch `seo/post-cutover`; one commit per task, `fix(seo): …`.

## Review Focus

- A backend outage while rendering an editorial must not 404 it: only an API 404 for a guest triggers `notFound()` (reuse `notFoundForGuest`; never hand-roll). Pinned in Task 2.
- A signed-in user on an unpublished or private editorial still gets the client behaviour (403 → "not public" message, not a 404). Pinned in Task 2.
- A problem with no `types` or no `authors` must still produce valid JSON-LD (no `undefined`, no empty-string URLs). Pinned in Task 4.
- Usernames/slugs with spaces, `&` or Vietnamese letters produce a percent-encoded, XML-escaped `<loc>`. Pinned in Task 1.
- An editorial whose problem has no name in the API response falls back to the code in its title. Pinned in Task 2.

---

### Task 1: Editorials sitemap + encoded `<loc>` paths

**Files:**
- Modify: `claoj/api/v2/sitemap.go`
- Modify: `claoj/api/router.go` (next to the other `sitemap-*.xml` routes)
- Test: `claoj/api/v2/sitemap_test.go`

**Interfaces:**
- Produces: `func SitemapEditorials(c *gin.Context)` on `GET /api/sitemap-editorials.xml` (served at `/sitemap-editorials.xml` by the existing nginx rewrite `^/(sitemap(-[a-z-]+)?\.xml)$`); index lists `BASE/sitemap-editorials.xml`.
- Produces: `func sitemapPath(segment string) string` = `escapeXML(url.PathEscape(segment))`. Use it for every variable segment in every sitemap handler (code, key, username, `<id>-<slug>`).

`SitemapEditorials`: codes of problems joined to `judge_solution` where the solution matches `publicEditorialCondition` (pass `time.Now()`) and the problem is public and not org-private; `<loc>BASE/problem/<code>/editorial</loc>`; `<lastmod>` = solution `publish_on` (`2006-01-02`).

- [ ] **Step 1: Write failing tests**
  - `TestSitemapEditorialsListsPublicOnly`: problems `farm` (public, solution public, publish_on yesterday), `draft` (public, solution publish_on tomorrow), `secret` (org-private, solution public) → body contains `<loc>BASE/problem/farm/editorial</loc>` and `<lastmod>`; no `draft`, no `secret`.
  - `TestSitemapIndexListsEditorials`: index contains `BASE/sitemap-editorials.xml`.
  - `TestSitemapEncodesNonASCII`: post id 96 slug `khởinghiệp` → `<loc>BASE/post/96-kh%E1%BB%9Finghi%E1%BB%87p</loc>`; user `a b&c` → `<loc>BASE/user/a%20b&amp;c</loc>`.
- [ ] **Step 2: Run** `cd claoj && go test ./api/v2/ -run 'TestSitemap' -v` → new tests FAIL.
- [ ] **Step 3: Implement** `sitemapPath`, `SitemapEditorials`, the index entry, the route; switch every handler's segments to `sitemapPath`.
- [ ] **Step 4: Run** `go test ./api/v2/ -run 'TestSitemap' -v` → PASS (old sitemap tests too); `go vet ./... && go test ./api/...` → PASS.
- [ ] **Step 5: Commit** `fix(seo): editorials sitemap; percent-encode sitemap paths`

### Task 2: Server-rendered editorial page

**Files:**
- Create: `claoj-web/src/app/[locale]/problem/[code]/editorial/EditorialPageContent.tsx` (the current `page.tsx` body, `'use client'`)
- Modify: `claoj-web/src/app/[locale]/problem/[code]/editorial/page.tsx` (becomes a server component)
- Delete: `claoj-web/src/app/[locale]/problem/[code]/editorial/layout.tsx` (its metadata moves to the page)
- Modify: `claoj-web/src/i18n/vi.json`, `claoj-web/src/i18n/en.json` (`SEO.editorial`)
- Test: `claoj-web/src/__tests__/lib/editorialMeta.test.ts`

**Interfaces:**
- Consumes: `fetchPublic<T>(path)`, `notFoundForGuest(missing)` from `@/lib/serverFetch`; `pageMetadata(locale, key, path, values)` from `@/lib/seo`; `Solution` from `@/types`.
- Produces:
  - `EditorialPageContent({ code, initial }: { code: string; initial?: { solution: Solution; problemName: string } | null })` — with `initial`, it renders immediately and skips its mount fetch; without it, behaves exactly as today.
  - `editorialMetaValues(code: string, problemName: string | null | undefined): { code: string; name: string }` exported from `claoj-web/src/lib/seo.ts` — `name` falls back to `code` when empty.

Server `page.tsx`: wrap both fetches in `cache()` — `fetchPublic<Solution>(\`/problem/${code}/solution\`)` and `fetchPublic<{ name: string }>(\`/problem/${code}\`)`. In both `generateMetadata` and the page:
1. call `await notFoundForGuest(solution.missing)`;
2. build metadata with `pageMetadata(locale, 'editorial', \`/problem/${code}/editorial\`, editorialMetaValues(code, problem.data?.name))`;
3. render `<EditorialPageContent code={code} initial={solution.data ? { solution: solution.data, problemName: problem.data?.name ?? '' } : null} />`.

Wrap the client component in `NextIntlClientProvider` exactly as `problem/[code]/page.tsx` does.

i18n `SEO.editorial`:
- vi: `"title": "Hướng dẫn giải {name}"`, `"description": "Hướng dẫn giải bài {code}: {name} trên CLAOJ, hệ thống chấm bài tự động."`
- en: `"title": "Editorial: {name}"`, `"description": "Editorial for {code}: {name} on CLAOJ."`

- [ ] **Step 1: Write failing test** `editorialMetaValues`: `('farm','Trang trại rau')` → `{code:'farm', name:'Trang trại rau'}`; `('farm','')`, `('farm', undefined)` → `name:'farm'`.
- [ ] **Step 2: Run** `cd claoj-web && npx jest src/__tests__/lib/editorialMeta.test.ts` → FAIL.
- [ ] **Step 3: Implement** `editorialMetaValues`, split `page.tsx` into server page + `EditorialPageContent.tsx`, delete `layout.tsx`, add i18n keys.
- [ ] **Step 4: Run** `npx jest && npx tsc --noEmit && npm run lint && npm run i18n:check` → PASS.
- [ ] **Step 5: Verify SSR** against a production build. Set `NEXT_PUBLIC_API_URL=https://claoj.edu.vn/api` and `SITE_URL=https://claoj.edu.vn` for both build and start. Run `npm run build`, then `PORT=3100 npm start` in the background.
  - `curl -s localhost:3100/problem/farm/editorial | grep -o '<title>[^<]*'` → `Hướng dẫn giải Trang trại rau | CLAOJ` (or that problem's actual name).
  - The server HTML contains at least 300 words of editorial text: strip tags and count.
  - `curl -s -o /dev/null -w '%{http_code}' localhost:3100/problem/does-not-exist-xyz/editorial` → `404`.

  Stop the server afterwards. If the production API is unreachable from the machine, record `Ruling: SSR curl not run — <error>` and continue.
- [ ] **Step 6: Commit** `fix(seo): server-render problem editorials with named titles`

### Task 3: Vietnamese problem meta description

**Files:**
- Modify: `claoj-web/src/app/[locale]/problem/[code]/page.tsx` (`generateMetadata`, the `const description = \`${problem.points} points | …\`` line)
- Modify: `claoj-web/src/lib/seo.ts`
- Test: `claoj-web/src/__tests__/lib/problemMeta.test.ts`

**Interfaces:**
- Produces: `problemMetaValues(p: { code: string; name: string; points: number; ac_rate: number }): { code: string; name: string; points: string; acRate: number }` in `lib/seo.ts`. `points` is formatted without trailing zeros (`1.5`, `1`, `10`). `acRate` is `Math.round(ac_rate)`, and `0` when the value is not finite.

Description = `getTranslations({ locale, namespace: 'SEO.problem' })('description', problemMetaValues(problem))`. The key already exists in vi: `"{code}: {name} - {points} điểm, tỷ lệ chấp nhận {acRate}%. Giải bài tập lập trình thi đấu này trên CLAOJ."`. Confirm en has the same key and add it if missing.

- [ ] **Step 1: Write failing tests:**
  - `{code:'triangular', name:'Số tam giác', points:1.5, ac_rate:68.4}` → `{points:'1.5', acRate:68}`.
  - `points:10` → `'10'`.
  - `ac_rate: NaN` → `acRate: 0`.
- [ ] **Step 2: Run** `npx jest src/__tests__/lib/problemMeta.test.ts` → FAIL.
- [ ] **Step 3: Implement** and wire it into `generateMetadata`. Leave the signed-in fallback branch unchanged.
- [ ] **Step 4: Run** `npx jest && npx tsc --noEmit && npm run lint && npm run i18n:check` → PASS.
- [ ] **Step 5: Commit** `fix(seo): Vietnamese problem meta descriptions`

### Task 4: Honest, absolute JSON-LD

**Files:**
- Modify: `claoj-web/src/components/seo/ProblemJsonLd.tsx`, `ArticleJsonLd.tsx`, `ContestJsonLd.tsx`, `PersonJsonLd.tsx`, `OrganizationJsonLd.tsx`
- Modify: `claoj-web/src/lib/seo.ts` (WebSite `inLanguage`, ~line 277)
- Test: `claoj-web/src/__tests__/components/jsonLd.test.ts`

**Interfaces:**
- Produces: each component file additionally exports its pure builder: `problemJsonLd(problem: ProblemDetail)`, `articleJsonLd(...)`, `contestJsonLd(...)`, `personJsonLd(...)`. Each builder takes the same props the component takes and returns a plain object. The component renders `<JsonLd data={builder(props)} />`.

Rules:
- Every URL is `${SITE_URL}…` (import from `@/lib/seo`). Remove every `window.location` and every hardcoded `https://claoj.edu.vn`.
- `problemJsonLd` returns:
  - `@type: 'LearningResource'`
  - `name: \`${code}: ${name}\``
  - `url: \`${SITE_URL}/problem/${code}\``
  - `inLanguage: 'vi'`
  - `learningResourceType: 'Exercise'`
  - `isAccessibleForFree: true`
  - `provider: { '@type': 'Organization', name: 'CLAOJ', url: SITE_URL }`
  - `teaches` and `keywords` built from `problem.types[].name`; omit both keys when there are no types.
  - `author` as `[{ '@type': 'Person', name, url: \`${SITE_URL}/user/${encodeURIComponent(username)}\` }]`; omit the key when there are no authors.
  - No `offers`, no `aggregateRating`, no `applicationCategory`.
- WebSite JSON-LD `inLanguage: 'vi'`.

- [ ] **Step 1: Write failing tests:**
  - `problemJsonLd` with authors `[{username:'nnktrang'}]` and types `[{name:'Toán học'}]` → `@type === 'LearningResource'`, `author[0].url === SITE_URL + '/user/nnktrang'`, `teaches` contains `'Toán học'`, and the result has no `aggregateRating` and no `offers`.
  - `problemJsonLd` with `authors: []` and `types: []` → no `author`, `teaches` or `keywords` keys, and `JSON.stringify` contains no `undefined`.
  - `articleJsonLd`, `contestJsonLd` and `personJsonLd` → every string value that starts with `/` or `http` starts with `SITE_URL`. The test walks the object.
- [ ] **Step 2: Run** `npx jest src/__tests__/components/jsonLd.test.ts` → FAIL.
- [ ] **Step 3: Implement.** Then `git grep -n "window.location" -- 'claoj-web/src/components/seo'` → no hits.
- [ ] **Step 4: Run** `npx jest && npx tsc --noEmit && npm run lint` → PASS.
- [ ] **Step 5: Commit** `fix(seo): LearningResource problem schema; absolute JSON-LD URLs`

---

## Out of scope

- **old.claoj.edu.vn noindex.** This is a server-side change in v1's nginx (`/root/claoj-docker`), done by the operator, not in this repo.
- **Homepage performance** (mobile PSI 56, LCP 6.4s, TBT 910ms). It needs its own plan.
- About/Terms/Privacy pages and exam-group landing pages.
