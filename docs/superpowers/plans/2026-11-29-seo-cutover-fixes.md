# SEO Cutover Fixes Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Keep claoj.edu.vn's search traffic when it moves from v1 (Django) to v2 tonight (2026-11-29 23:00): a full sitemap on v1-compatible URLs, old `/pdf/*.pdf` links redirected, and real 404s instead of soft 200s.

**Architecture:** The Go backend already has sitemap handlers (`claoj/api/v2/sitemap.go`) under `/api/sitemap*.xml`, but they emit wrong paths and nothing routes `/sitemap.xml` to them. Fix the paths, add a legacy-PDF redirect handler, and route both from `scripts/v2-nginx/v2.conf` with internal rewrites into the existing `location /api/`. In `claoj-web`, drop the 12-URL `app/sitemap.ts`, validate the locale segment, and call `notFound()` for guests when the API says 404.

**Tech Stack:** Go 1.x + gin + gorm (sqlite in tests, testify `require`); Next.js 16 app router + next-intl (`localePrefix: 'never'`), jest; nginx.

**Spec:** SEO audit `beta.claoj.edu.vn-audit/FULL-AUDIT-REPORT.md` + cutover findings (Search Console baseline, 90 days to 2026-11-26): 1,803 clicks; 26 of the top 200 pages are `/pdf/<uuid>.pdf` and 404 on v2; v1 sitemap has 7,300 URLs (users 5,703, problems 1,424, editorials 354, contests 88, posts 64, orgs 19); v2 serves 12. Runbook: `docs/cutover-2026-11-29.md`.

## Global Constraints

- Public URL shapes must match v1 (v2 already serves them; verified on beta): `/problem/<code>`, `/contest/<key>`, `/user/<username>`, `/post/<id>-<slug>`, `/organization/<id>-<slug>`, `/about`, `/problems`, `/contests`, `/users`, `/ratings`, `/organizations`, `/post`.
- No trailing slash in emitted URLs (v2 308s `/x/` → `/x`).
- Base URL only from `siteBase()` (`getBaseURL`, sitemap.go:361) on the backend and `SITE_URL` from `@/lib/seo` on the web. Never from request headers.
- Sitemaps list only content an anonymous visitor can see (keep the existing `is_public`/`is_organization_private`/`is_visible`/`is_private`/`is_unlisted`/`visible + publish_on` filters).
- No new dependencies.
- Do not touch `scripts/` other than `scripts/v2-nginx/v2.conf`; deploying nginx/containers is the operator's job (cutover.sh), not this plan's.
- Commit after each task on branch `seo/cutover-fixes`; messages `fix(seo): …`.

## Review Focus

- A backend outage or 5xx during SSR must NOT produce 404 pages (would deindex real pages): only an API **404** may trigger `notFound()`. Pinned in Task 4.
- A signed-in member viewing an org-private/hidden problem, contest, user or post that the anonymous SSR fetch can't see must still get the page (client refetch), not a 404. Pinned in Task 4 (guest-only rule).
- `/pdf/<file>` for a private or org-private problem must 404, not reveal the problem code. Pinned in Task 2.
- Usernames/slugs/codes with `&`, `<`, quotes in sitemap `<loc>` must be XML-escaped. Pinned in Task 1.
- `/robots.txt`, `/favicon.ico`, `/sitemap.xml` must keep working after the locale guard (they contain a dot). Pinned in Task 3 and Task 5 verification.

---

### Task 1: Sitemap handlers emit v1-compatible URLs

**Files:**
- Modify: `claoj/api/v2/sitemap.go`
- Test: `claoj/api/v2/sitemap_test.go` (create)

**Interfaces:**
- Produces: unchanged routes `GET /api/sitemap.xml`, `/api/sitemap-static.xml`, `/api/sitemap-problems.xml`, `/api/sitemap-contests.xml`, `/api/sitemap-users.xml`, `/api/sitemap-blog-posts.xml`, `/api/sitemap-organizations.xml` (router.go:487-494). The index's child `<loc>`s are `<base>/sitemap-<name>.xml` (served at site root by Task 3).

Changes:
- Index: drop the `sitemap-problem-groups.xml` entry (filter-param URLs are thin). Remove the route and `SitemapProblemGroups` too.
- Static: paths exactly `/`, `/problems`, `/contests`, `/users`, `/ratings`, `/organizations`, `/post`, `/about` (drop `/blog`, `/rankings`, `/submissions`).
- Users pagination is broken today: page 1 holds 1,000 of ~5,700 users and the "next page" is a sitemap URL appended *inside* the `<urlset>` (sitemap.go ~278-286), so Google treats it as a page and never finds pages 2+. Fix: remove that append; the index counts listed users (same `Where` as `SitemapUsers`) and emits one `<sitemap>` per page, `BASE/sitemap-users.xml?page=N` for N = 1..ceil(count/1000) (at least 1). Keep `pageSize := 1000`.
- Problems `/problem/<code>`; contests `/contest/<key>`; users `/user/<username>`; posts `/post/<id>-<slug>` (select `id, slug`); organizations `/organization/<id>-<slug>` (select `id, slug`).
- Every `<loc>` value goes through `escapeXML`.
- Remove every `<lastmod>` built from `time.Now()`; for posts emit `<lastmod>` from `publish_on` (`2006-01-02`). Keep `changefreq`/`priority` as they are.

- [ ] **Step 1: Write failing tests** in `sitemap_test.go`, sqlite `:memory:` setup like `setupCMSDB` (admin_cms_test.go:21) migrating `Problem, Contest, BlogPost, Organization, AuthUser, Profile` (+ whatever those need), router via `cmsRouter(0, GET, path, handler)` and `doRequest`:
  - `TestSitemapProblemsUsesProblemPath`: public problem `aplusb` and org-private `secret` → body contains `<loc>BASE/problem/aplusb</loc>`, not `secret`, not `/problems/aplusb`, not `<lastmod>`.
  - `TestSitemapContestsUsesContestPath`: visible public contest `c1` → `<loc>BASE/contest/c1</loc>`.
  - `TestSitemapBlogPostsUseIdSlug`: post id 7 slug `mot-so-nguon` visible, publish_on 2026-01-02 → `<loc>BASE/post/7-mot-so-nguon</loc>` and `<lastmod>2026-01-02</lastmod>`; future post absent.
  - `TestSitemapOrganizationsUseIdSlug`: org id 6 slug `thpt_dh` → `<loc>BASE/organization/6-thpt_dh</loc>`.
  - `TestSitemapUsersEscapesXML`: active listed user `a&b` → `<loc>BASE/user/a&amp;b</loc>`.
  - `TestSitemapIndexAndStatic`: with 0 users the index lists static, problems, contests, users `?page=1`, blog-posts, organizations, and none `problem-groups`; static contains `BASE/ratings` and `BASE/post`, not `/blog` or `/submissions`.
  - `TestSitemapUsersPaginatedFromIndex`: 1,001 listed users → index contains `sitemap-users.xml?page=1` and `?page=2`, not `?page=3`; `GET /sitemap-users.xml?page=2` has exactly 1 `<url>` and no `sitemap-users.xml` inside its `<urlset>`.
  - BASE = whatever `siteBase()` returns in tests (set it via the existing config the same way other tests do, or compare against `siteBase()`).
- [ ] **Step 2: Run** `cd claoj && go test ./api/v2/ -run TestSitemap -v` → FAIL (old paths).
- [ ] **Step 3: Implement** the changes above in `sitemap.go` and remove the problem-groups route in `api/router.go:490`.
- [ ] **Step 4: Run** `go test ./api/v2/ -run TestSitemap -v` → PASS; then `go vet ./... && go test ./api/...` → PASS.
- [ ] **Step 5: Commit** `fix(seo): sitemap URLs match v1/v2 public paths`

### Task 2: Legacy `/pdf/<file>` redirect

**Files:**
- Create: `claoj/api/v2/legacy_pdf.go`
- Modify: `claoj/api/router.go` (next to the sitemap routes, ~line 487)
- Test: `claoj/api/v2/legacy_pdf_test.go`

**Interfaces:**
- Produces: `func LegacyPDFRedirect(c *gin.Context)` on `GET /api/legacy-pdf/:file`. Task 3 rewrites `/pdf/<file>` to it.

Behavior: reject `:file` unless `storage.ValidPDFURL("/pdf/"+file)` → 404. Look up one problem with `pdf_url = "/pdf/"+file AND is_public = true AND is_organization_private = false`. Found → `301` with `Location: /problem/<code>` and `Cache-Control: public, max-age=86400`. Not found (or private) → `404` JSON `apiError("not found")`.

- [ ] **Step 1: Write failing tests:**
  - `TestLegacyPDFRedirectsPublicProblem`: problem `triangular`, `pdf_url="/pdf/72137fb3-a657-4c3e-ae9f-ba1dbb4b7266.pdf"`, public → GET `/legacy-pdf/72137fb3-a657-4c3e-ae9f-ba1dbb4b7266.pdf` → 301, Location `/problem/triangular`.
  - `TestLegacyPDFHidesPrivateProblem`: same but `is_public=false` → 404; and `is_organization_private=true` → 404.
  - `TestLegacyPDFUnknownFile`: no match → 404.
  - `TestLegacyPDFRejectsTraversal`: `:file` = `..` → 404.
- [ ] **Step 2: Run** `go test ./api/v2/ -run TestLegacyPDF -v` → FAIL (undefined).
- [ ] **Step 3: Implement** `LegacyPDFRedirect` and register `apiv2.GET("/legacy-pdf/:file", v2.LegacyPDFRedirect)`.
- [ ] **Step 4: Run** `go test ./api/v2/ -run TestLegacyPDF -v` → PASS; `go test ./api/...` → PASS.
- [ ] **Step 5: Commit** `fix(seo): 301 v1 /pdf/<file> links to the problem page`

### Task 3: Route sitemap and PDFs through nginx; drop the Next sitemap; tighten robots

**Files:**
- Modify: `scripts/v2-nginx/v2.conf` (server block, before `location /api/events`, ~line 84)
- Delete: `claoj-web/src/app/sitemap.ts`
- Modify: `claoj-web/src/app/robots.ts`

**Interfaces:**
- Consumes: Task 1 routes, Task 2 route.

nginx, inside `server { … }` (server-level `rewrite … last` re-enters location matching, so the existing `location /api/` proxy settings apply):

```nginx
    # SEO: sitemaps and v1 PDF links are served by the backend.
    rewrite ^/(sitemap(-[a-z-]+)?\.xml)$ /api/$1 last;
    rewrite ^/pdf/([^/]+)$ /api/legacy-pdf/$1 last;
```

robots.ts: `allow: ['/']`; `disallow` = existing list plus `'/login'`, `'/submissions'`, `'/submission/'`; keep `sitemap: \`${SITE_URL}/sitemap.xml\`` but import `SITE_URL` from `@/lib/seo` instead of redefining it.

- [ ] **Step 1: Delete** `src/app/sitemap.ts`; update `robots.ts`.
- [ ] **Step 2: Run** in `claoj-web`: `npx tsc --noEmit && npm run lint && npm test` → all pass; `grep -rn "app/sitemap\|from './sitemap'" src` → no hits.
- [ ] **Step 3: Edit** `v2.conf` as above.
- [ ] **Step 4: Verify** syntax: `docker run --rm -v "$PWD/scripts/v2-nginx/v2.conf:/etc/nginx/conf.d/default.conf:ro" nginx:stable nginx -t` → `syntax is ok`. If upstream names fail to resolve in that container, add `--add-host v2_backend:127.0.0.1 --add-host v2_web:127.0.0.1`; if docker is unavailable, record "nginx -t not run" in the commit body (the operator's `cutover.sh --dry-run` runs `nginx -t` in the live container).
- [ ] **Step 5: Commit** `fix(seo): serve backend sitemap and v1 PDF redirects; robots tweaks`

### Task 4: Real 404s for missing problems, contests, users, posts (guests only)

**Files:**
- Create: `claoj-web/src/lib/serverFetch.ts`
- Test: `claoj-web/src/__tests__/lib/serverFetch.test.ts`
- Modify: `claoj-web/src/app/[locale]/problem/[code]/page.tsx:16-22,54-57,70`
- Modify: `claoj-web/src/app/[locale]/contest/[key]/page.tsx:17-23,63-66,79`
- Modify: `claoj-web/src/app/[locale]/user/[username]/page.tsx:16-22,56-59,72`
- Modify: `claoj-web/src/app/[locale]/post/[slug]/page.tsx:17-23,45,59-62,76`

**Interfaces:**
- Produces:
  - `type Fetched<T> = { data: T | null; missing: boolean }` — `missing` true only when the API answered HTTP 404.
  - `async function fetchPublic<T>(path: string): Promise<Fetched<T>>` — `api.get(path)`; on axios error with `response.status === 404` → `{data:null, missing:true}`; any other error → `{data:null, missing:false}`.
  - `async function notFoundForGuest(missing: boolean): Promise<void>` — if `missing` and the request has neither `access_token` nor `refresh_token` cookie (`cookies()` from `next/headers`; same rule as `proxy.ts` `loginRedirect`), call `notFound()`.

Each page: its `cache(...)` fetcher returns `fetchPublic(...)`; in both `generateMetadata` and the page component call `await notFoundForGuest(result.missing)` before using `result.data`. Signed-in visitors keep today's behavior (shell + client refetch). Post page also: canonical becomes `${SITE_URL}/post/${post.id}-${post.slug}` when `post` is present (fixes `/post/100` vs `/post/100-slug` both self-canonical).

- [ ] **Step 1: Write failing tests** (mock `@/lib/api` and `next/headers`, `next/navigation`):
  - `fetchPublic returns missing on 404`: api.get rejects `{response:{status:404}}` → `{data:null, missing:true}`.
  - `fetchPublic is not missing on 500 or network error`: rejects `{response:{status:500}}` and `new Error('ECONNREFUSED')` → `missing:false`.
  - `fetchPublic returns data`: resolves `{data:{code:'x'}}` → `{data:{code:'x'}, missing:false}`.
  - `notFoundForGuest calls notFound for guests`: no cookies, missing true → `notFound` called.
  - `notFoundForGuest spares signed-in users`: cookie `refresh_token` present → not called; missing false → not called.
- [ ] **Step 2: Run** `npx jest src/__tests__/lib/serverFetch.test.ts` → FAIL (module not found).
- [ ] **Step 3: Implement** `serverFetch.ts`, then switch the four pages to it.
- [ ] **Step 4: Run** `npx jest && npx tsc --noEmit && npm run lint` → PASS.
- [ ] **Step 5: Commit** `fix(seo): 404 for missing problem/contest/user/post pages`

### Task 5: Reject unknown locale segments

**Files:**
- Modify: `claoj-web/src/app/[locale]/layout.tsx` (top of the layout component, after `const { locale } = await params;`, ~line 130)

**Interfaces:**
- Consumes: `routing` from `@/navigation`; `hasLocale` from `next-intl`; `notFound` from `next/navigation`.

`if (!hasLocale(routing.locales, locale)) notFound();` — stops `/llms.txt`, `/foo.bar`, `/index.md` rendering the app with `<html lang="llms.txt">` and 200.

- [ ] **Step 1: Implement** the guard.
- [ ] **Step 2: Run** `npx tsc --noEmit && npm run lint && npm test` → PASS.
- [ ] **Step 3: Verify** against a production build: `npm run build && (PORT=3100 npm start &) && sleep 8`, then:
  - `curl -s -o /dev/null -w "%{http_code}" localhost:3100/llms.txt` → `404`
  - `curl -s -o /dev/null -w "%{http_code}" localhost:3100/foo.bar` → `404`
  - `curl -s -o /dev/null -w "%{http_code} %{content_type}" localhost:3100/robots.txt` → `200 text/plain…`
  - `curl -s -o /dev/null -w "%{http_code}" localhost:3100/favicon.ico` → `200`
  - `curl -s -o /dev/null -w "%{http_code}" localhost:3100/` → `200`
  Stop the server afterwards. (Backend calls may fail locally; the status codes above don't depend on it.)
- [ ] **Step 4: Commit** `fix(seo): 404 for unknown locale segments`

---

## Out of scope (follow-ups after cutover)

- Server-render `problem/[code]/editorial/page.tsx` (354 v1 URLs; 11 clicks/90d) and add editorials to the sitemap.
- Vietnamese problem meta descriptions, list-page `generateMetadata`, JSON-LD absolute URLs / LearningResource, About/Terms/Privacy pages, homepage performance (mobile PSI 49).
