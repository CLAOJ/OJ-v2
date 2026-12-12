# Mobile UI/UX re-review (public), claoj-web, 2026-12-12

Source review only (read files; do not edit anything, do not run builds). Working dir: F:/Coding/CLAOJ/OJ-v2/claoj-web.

Scope: every public page and shared component: src/app/[locale]/** except src/app/[locale]/admin/**, plus src/components/** except src/components/admin/**.

Context: the 2026-12-11 review is in .ui-design/reviews/mobile-20261211-public-pi.md (and the summary .ui-design/reviews/mobile-20261211.md).
Since then two lines of work merged into main (merge 48c97f2):
- ours: 16px / touch-sized inputs (`text-base sm:text-sm`, `h-11 sm:h-9`), theme tokens instead of raw palette colours, labels linked to controls, delete account, phone layouts for home/profile/settings.
- theirs (3af725f and earlier): problem page tabs on phones (statement / code / comments) with a textarea PhoneCodeEditor for touch, problems & submissions filters behind a toggle button, contest list as cards on phones, compacted navbar (h-14) / footer / drawer, IosInputZoomFix, rows-per-page dropdown, problem points hidden until asked.

Breakpoints: phone = below 640px (sm), tablet up to 1023px (lg). Rules: form controls 16px on phones; touch targets >= 40px on phones; theme tokens only (bg-card, text-muted-foreground, text-success, ...), no raw hex / bg-white / raw palette except data colours (ratings, verdicts, charts, syntax themes, print CSS); every label linked to its control; no page-level horizontal scroll; desktop (>= lg) must not regress.

Produce:
1. Status of every 12-11 finding in scope: FIXED / STILL OPEN / CHANGED (one line each, with file:line evidence).
2. NEW findings introduced by the merged work (especially the "theirs" items above, and seams where both sides met: problem page, problems list, submissions, pagination, test-case results, contest pages). Each: severity (High / Medium / Low), file:line, what breaks on a 360px phone, the concrete fix.
3. A top-10 list to fix next, most impact first, preferring one-edit-in-a-shared-component fixes.
Be concrete; verify every claim in the source; no generic advice.

Write the report to .ui-design/reviews/mobile-20261212-public-pi.md.
