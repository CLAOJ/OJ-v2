**Review result: changes are needed, especially in test-data editing, shared dialog focus handling, and destructive-action confirmation.**

Reviewed checkout `26bcdc01d56e1ac0a66370c3d19ac46bb2a833ea` against the supplied measurements. No source edits, builds, tests, or live-site requests were made.

Path abbreviations below:

- `A/` = `src/app/[locale]/admin/`
- `C/` = `src/components/admin/`
- `U/` = `src/components/ui/`
- `H/` = `src/hooks/`

**1. Dialog measurements: confirmed findings and false positives**

The 100 attempts contain **72 detected dialogs and 28 `noDialog` results**. Of the detected dialogs:

| Measurement | Result |
|---|---:|
| Unnamed | 58 |
| Focus initially outside | 5 |
| Tab or Shift+Tab escaped | 14 |
| Focus returned to `BODY` | 12 |
| Declared modal | All 72 |
| Fit the measured viewport | All 72 |
| Closed with Escape | All 72 |
| Used shared Dialog | All 72 |

The successful viewport and Escape results apply to the detected dialogs; they do not establish accessibility of the custom overlays omitted by the detector.

**D1 — Medium — CONFIRMED: shared dialog titles do not automatically name dialogs**

**Source:** `U/Dialog.tsx:143`, especially `:146–152`; dialog name consumption at `:86`. Descriptions have the same defect at `:161–170`.

`DialogTitle` registers an ID only when its caller explicitly supplies one. Most callers render a visible heading without an ID, leaving `aria-labelledby` undefined. This explains the **58 unnamed measurements**.

The following table accounts for the measured unnamed groups and their source anchors:

| Measured group | Source |
|---|---|
| Achievement creation | `A/achievements/page.tsx:328` |
| Blog creation/editing; deletion | `A/blog-posts/page.tsx:419`, `:582` |
| Class creation | `A/classes/page.tsx:271` |
| Comment editing; deletion | `A/comments/page.tsx:415`, `:530` |
| Contest deletion | `A/contests/page.tsx:257` → `U/ConfirmDialog.tsx:109` |
| Flat-page creation | `A/flat-pages/page.tsx:262` |
| Group creation/editing; deletion | `A/groups/page.tsx:403`, `:301` |
| Language-limit creation | `A/language-limits/page.tsx:313` |
| Language creation/editing/deletion | `A/languages/page.tsx:480`, `:501`, `:522` |
| License creation | `A/licenses/page.tsx:291` |
| Config creation | `A/misc-configs/page.tsx:254` |
| Navigation creation/editing/deletion | `A/navigation-bars/page.tsx:325`, `:460` |
| Problem deletion | `A/problems/page.tsx:315` → shared confirmation |
| Redirect creation | `A/redirects/page.tsx:237` |
| Submission deletion | `A/submissions/page.tsx:487` → shared confirmation |
| Taxonomy creation/deletion | `A/taxonomy/page.tsx:496`, `:611` |
| User deletion | `A/users/page.tsx:551` → shared confirmation |
| Delete all test cases | `A/problems/[code]/data/page.tsx:152` → confirmation provider |
| Translation creation | `A/problems/[code]/translations/page.tsx:122` |
| Announcement creation | `A/contests/[key]/announcements/page.tsx:116` |

**What the admin experiences:** screen readers encounter a modal without its visible title being announced.

**Fix:** generate an ID with `useId()` inside `DialogTitle` and `DialogDescription`, honoring an explicit supplied ID. Register and clean up that effective ID. This repairs the callers and `ConfirmDialog` centrally.

The named measurements are supported by explicit IDs: both clones, judge creation, user creation, user editor, and ban dialog. They are **not affected by the missing-title-ID defect**.

---

**D2 — Medium — CONFIRMED: disabled controls break initial focus and trapping**

**Source:** `H/useFocusTrap.ts:10`, `:60–73`, `:83–94`.

The focusable selector includes disabled and hidden controls. Initial focus attempts the first matching element, and wrapping assumes the first and last matches are actually tabbable.

This explains these measured failures:

| Measurement | Source explanation |
|---|---|
| Languages Edit: initial focus remains on opener; Tab and Shift+Tab escape, both widths | First field is disabled at `A/languages/page.tsx:199`. |
| Navigation Edit: same failure, both widths | First field is disabled at `A/navigation-bars/page.tsx:342`. |
| Taxonomy desktop “Delete” capture: focus outside and both directions escape | The captured content is actually the **edit form**, whose first field is disabled at `A/taxonomy/page.tsx:511`. |
| Judge creation: forward Tab escapes, both widths | Final Create button is disabled while the name is empty: `A/judges/page.tsx:382`. |
| Contest/problem/user phrase deletion: forward Tab escapes, both widths | Final Confirm button is disabled until the phrase matches: `U/ConfirmDialog.tsx:155`. |

**Fix:** centrally enumerate enabled, visible, tabbable elements, including disabled-fieldset handling. When focus is on the container or outside the current eligible set, explicitly move it inside. With no eligible controls, keep focus on the dialog container and prevent Tab escape.

---

**D3 — Medium — CONFIRMED: focus restoration fails for unmounted dialogs and autofocus inputs**

**Source:** `H/useFocusTrap.ts:28–39`; `U/ConfirmDialog.tsx:131`.

Restoration runs when `isActive` becomes false, **not during unmount cleanup**. Conditionally mounted dialogs disappear while their hook still has `isActive=true`.

Confirmed examples:

- Groups create/edit return to `BODY`: conditional mounts at `A/groups/page.tsx:276` and `:288`; their inner Dialog is always open at `:400`.
- User editor mobile returns to `BODY`: conditional editor mounting at `A/users/page.tsx:411`; always-open Dialog at `C/UserEditorModal.tsx:59`.
- Phrase confirmations return to `BODY`: the input has native `autoFocus` at `U/ConfirmDialog.tsx:131`, while opener capture happens later in a passive effect. The captured element can therefore be the input itself rather than the opener.

The taxonomy mobile `BODY` result occurred with two overlays; it is not clean evidence of an isolated taxonomy restoration failure.

**Fix:** capture the opener before focus moves, remove redundant native `autoFocus`, and restore during deactivation **and unmount**, after the closing layer is removed. Check that the target remains connected; otherwise use a deliberate fallback near the affected row.

---

**D4 — Medium — CONFIRMED: user editor loading/error states have no visible dismissal control**

**Source:** `C/UserEditorModal.tsx:59–71`.

The desktop capture—“Edit user:” with no username, no close control, and escaping focus—is the loading branch. It renders a skeleton with no controls. The error branch similarly renders only an error paragraph.

**What the admin sees:** an editor overlay that requires Escape or backdrop interaction while loading; a failed request leaves no visible Cancel/Close button.

**Fix:** keep a named header close button mounted in loading, error, and loaded states. Add an error retry action. Apply D2’s zero-control trapping fix.

The capture is **not evidence that the loaded editor always lacks a Close/Cancel control**: its loaded footer exists at `C/UserEditorModal.tsx:433`.

---

**D5 — Medium — CONFIRMED: five custom overlays bypass shared dialog behaviour**

| Custom overlay | Source | Concrete defects |
|---|---|---|
| Contest-tag create/edit | `A/contests/tags/page.tsx:275` | No dialog role/name/modal semantics, focus trap, Escape handling, restoration, or height containment. |
| Organization create/edit | `C/OrganizationEditModal.tsx:67` | No dialog semantics, trap, Escape handling, restoration, or body lock. Header X at `:73` is unnamed. |
| Batch rejudge | `A/submissions/page.tsx:229` | No dialog semantics, trap, Escape handling, restoration, padding, or bounded scrolling. |
| Test-case content editor | `A/problems/[code]/data/page.tsx:313` | No dialog semantics, trap, Escape handling, restoration, or body lock. Competing panel/body caps at `:326` and `:356`. |
| Ticket assignment | `A/tickets/[id]/page.tsx:655` | No dialog semantics, trap, Escape handling, restoration, or body lock. |

**What the admin experiences:** background controls remain keyboard-accessible, Escape may do nothing, and closing loses the editing position. Tag and batch panels can exceed shorter viewports.

**Fix:** migrate these five implementations to the repaired shared Dialog, with a persistent named header and scrollable body.

**FALSE POSITIVE — old nested-clone finding:** both clone components now use ordinary shared Dialog content, without inner fixed overlays: `C/CloneContestModal.tsx:57`, `C/CloneProblemModal.tsx:59`. Their measured single overlay, naming, focus containment, Escape, and opener return support the fix.

---

**D6 — Medium — CONFIRMED: dialog handling has no topmost-layer coordination**

**Source:** `H/useFocusTrap.ts:76–100`; independent dialog states at `A/taxonomy/page.tsx:48–52`; async edit completion at `:120–129`.

Every active trap installs its own document Escape listener. There is no active-layer stack or background inertness. Two shared dialogs can therefore both respond to the same Escape.

The two-layer measurements need different treatment:

- **Submissions mobile Delete:** two overlays are source-supported. Batch rejudge remains open independently of row deletion (`A/submissions/page.tsx:228`, `:487`), and its custom overlay does not trap focus.
- **Taxonomy mobile Delete:** two overlays are possible because an asynchronous edit request can complete after another action opens a deletion dialog.
- **Taxonomy desktop Delete:** **FALSE POSITIVE as a delete-dialog focus diagnosis**. The recorded form has editable group fields and “Save Changes”; the real delete dialog at `A/taxonomy/page.tsx:608` has only cancellation and deletion actions.

**Fix:** let only the topmost dialog own Escape and focus containment; make underlying content inert and coordinate scroll locks. Cancel or ignore stale edit-detail requests.

A related source-only defect exists in `C/EntityPicker.tsx:111`: Escape closes its popup without stopping propagation, so the same key also closes its parent Dialog. Stop propagation when the picker consumes Escape.

---

**Every `noDialog` action**

“False positive” below means the result must not be interpreted as a missing modal or missing confirmation.

| Action, both widths unless stated | Classification | Source-backed explanation |
|---|---|---|
| Contest tags Create/Edit | **CONFIRMED**, Medium | Custom modal without role: `A/contests/tags/page.tsx:275`; D5. |
| Contest tags Delete | **FALSE POSITIVE** for missing confirmation | Handler awaits `confirm(...)` at `A/contests/tags/page.tsx:186`. The measurement does not establish that the handler was reached. |
| Name styles Add rank | **FALSE POSITIVE** | Intentionally appends an inline draft row: `A/name-styles/page.tsx:145`. |
| Organizations Create/Edit | **CONFIRMED**, Medium | Custom modal without role: `C/OrganizationEditModal.tsx:67`; D5. |
| Submissions Batch Rejudge | **CONFIRMED**, Medium | Custom modal without role: `A/submissions/page.tsx:229`; D5. |
| Submissions Delete, desktop | **FALSE POSITIVE** for missing confirmation | Enabled row action sets `deleteTarget` at `:467`; shared confirmation exists at `:487`. Queued/processing rows are disabled at `:468`. |
| Taxonomy Edit | **FALSE POSITIVE** for missing implementation | Detail fetch precedes opening at `A/taxonomy/page.tsx:120–129`. A later “Delete” capture contains that edit form. |
| Problem data Batch Upload | **FALSE POSITIVE** | Selects the inline batch-upload mode; file selection is rendered at `A/problems/[code]/data/page.tsx:494–525`. |
| Problem data View/Edit Input | **CONFIRMED**, Medium | Custom overlay at `A/problems/[code]/data/page.tsx:313`; it also waits for fetched content before appearing. |
| Problem Add Clarification | **CONFIRMED**, Medium | Trigger button has no click handler at `A/problems/[code]/clarifications/page.tsx:94`; `DialogTrigger asChild` merely returns children at `U/Dialog.tsx:224–226`. Clicking cannot open it. |
| New Announcement, mobile | **FALSE POSITIVE** for a missing trigger | Explicit `onClick={openCreate}` at `A/contests/[key]/announcements/page.tsx:109`; the desktop attempt captured the dialog. The mobile miss’s cause is not established. |
| Judges Disable; judge detail Disable | **CONFIRMED**, High | Direct mutation at `A/judges/page.tsx:305` and `A/judges/[id]/page.tsx:392`; no confirmation. See B3. |

For the broken clarification trigger, fix `DialogTrigger asChild` centrally by composing the child’s existing click handler with opening behaviour. Adding an explicit handler at the clarification page is the smaller local repair.

---

**Phone-size and label flags inside dialogs**

| Flag group | Verdict, severity, source and fix |
|---|---|
| Switch buttons measuring 36×20 in blog, class, flat-page, language, and user forms | **CONFIRMED, Medium.** Shared root is `h-5 w-9` at `U/Switch.tsx:12`. Give the root a ≥40px phone hit area while retaining a smaller visual track. |
| Extra native input reported alongside a switch | **FALSE POSITIVE as a separate interactive target.** `U/Switch.tsx:10` delegates to Radix, which supplies its form input. Fix the visible switch target; do not enlarge the hidden proxy independently. |
| Blog author removal buttons, 18×18 | **CONFIRMED, Medium.** `C/EntityPicker.tsx:87–89`. Enlarge the shared chip-removal hit area on phones. |
| User editor tabs, 38px high | **CONFIRMED, Low.** `C/UserEditorModal.tsx:169` uses `py-2 text-sm` with borders. Add `min-h-10`. |
| Achievement checkboxes | **CONFIRMED, Low.** Labels at `A/achievements/page.tsx:385–391` have no padding/minimum height. Make the complete label row ≥40px. |
| Comment hidden checkbox | **CONFIRMED, Low.** Small input and unpadded linked label at `A/comments/page.tsx:478–487`. Enlarge the whole labelled target. |
| Group permission checkboxes | **CONFIRMED, Low.** The label is clickable, but a one-line `text-sm p-2` bordered row at `A/groups/page.tsx:347` is approximately 38px high. Add `min-h-10`. |
| Clone-contest checkbox glyphs | **FALSE POSITIVE.** They sit inside large clickable `p-3` labels with two text lines at `C/CloneContestModal.tsx:99` and `:112`. |
| Clone-problem checkbox glyphs | **CONFIRMED, Low.** Clickable labels exist but are only unpadded text rows: `C/CloneProblemModal.tsx:101`, `:111`, `:121`. Add minimum-height label rows. |
| Judge-routing checkbox glyphs | **FALSE POSITIVE as 13px standalone targets; remaining sizing issue is CONFIRMED, Low.** Linked labels include explanatory text at `C/JudgeRoutingFields.tsx:38–53`, but do not guarantee 40px height. Add `min-h-10` to the labels. |
| Clone-problem Cancel/Clone buttons, 24px high on phones | **CONFIRMED, Medium.** They combine `h-10 flex-1` at `C/CloneProblemModal.tsx:138`, `:145` with the shared column footer at `U/Dialog.tsx:189`. Use `min-h-10 flex-none sm:flex-1` or shared Button. |
| Translation fields lack labels | **CONFIRMED, Medium.** Sibling Labels have no `htmlFor`, and fields have no IDs: `A/problems/[code]/translations/page.tsx:127`, `:140`, `:149`. Add matched IDs. |
| Announcement title/body lack labels | **CONFIRMED, Medium.** Same problem at `A/contests/[key]/announcements/page.tsx:121`, `:129`. |
| Desktop controls under 40px / text under 16px | **FALSE POSITIVE under the supplied desktop rules.** Shared responsive sizing is intentional, e.g. `U/Button.tsx:24–27`. No detected dialog had phone input text under 16px. |

**2. Additional behaviour findings from source**

**B1 — High — test-case editor can save empty content and does not display edits**

**Source:** `A/problems/[code]/data/page.tsx:293–295`, `:337`, `:357–363`.

Opening initializes `viewingContent.data` to `''`. The textarea displays `selectedTestCaseContent.input_data/output_data`, but typing updates **only** `viewingContent.data`. Save submits that separate draft.

**Admin sees:** typing snaps back to fetched text; clicking Save without typing sends an empty string despite displaying existing content.

**Fix:** initialize a draft from the fetched content and bind both textarea and Save to that draft. Disable saving until content loads. Invalidate `['test-case-content', code, id]` after saving; currently only `['problem-data', code]` is invalidated at `:129`, so reopening can show stale content.

---

**B2 — High — selecting batch files can replace every test case without confirmation**

**Source:** `A/problems/[code]/data/page.tsx:181–195`, `:513`; replacement semantics also stated in `src/i18n/vi.json:2276`.

When subtask points are empty, the code immediately uploads the selected files in replacement mode. The nearby “Delete all” action is confirmed, but this equivalent destructive replacement is not.

**Fix:** retain the selected files, show a confirmation naming the problem and existing test count, and submit only after confirmation. Distinguish “append subtask” from “replace all tests” explicitly.

---

**B3 — High — judge disabling/blocking has no confirmation**

**Source:** `A/judges/page.tsx:286`, `:305`; `A/judges/[id]/page.tsx:375`, `:392`.

Both list and detail issue operational mutations immediately. The supplied blocked POST observation corroborates Disable.

**Admin sees:** one click changes judge availability without reviewing the target.

**Fix:** use a shared judge-action confirmation naming the judge and action, then execute the mutation. Add visible failure handling to these mutations (`A/judges/page.tsx:89–115`, detail `:109–135`).

---

**B4 — High — disabling another user’s authentication factors is immediate**

**Source:** `C/UserEditorModal.tsx:416`, `:425`; endpoint mutation at `:138–145`.

The security tab directly disables TOTP or WebAuthn. Opening the editor is not a confirmation of either specific action.

**Fix:** require a danger confirmation naming the user and factor before calling `setSecurity`. Preserve the existing error toast.

---

**B5 — Medium — disqualification immediately changes participation status**

**Source:** `A/contests/[key]/participations/page.tsx:180`.

The destructive button directly calls `disqualifyMutation.mutate(...)`.

**Fix:** confirm the contestant and contest before mutation. Apply the same explicit review step to reinstatement if that action affects published results.

---

**B6 — Medium — four search boxes do not filter anything**

| Page | Source |
|---|---|
| Tickets | `A/tickets/page.tsx:39–49`: search changes the query key, but is never added to API filters. |
| Languages | `A/languages/page.tsx:77`, `:357–359`: search is neither sent nor applied locally. |
| Licenses | `A/licenses/page.tsx:60`, `:171–173`: same. |
| Navigation bars | `A/navigation-bars/page.tsx:58`, `:201–203`: same. |

**Admin sees:** typing changes the box, and tickets refetch, but rows remain unfiltered.

**Fix:** wire server-side search through the list API and reset to page 1. Ticket API already supports `search` at `src/lib/adminApi.ts:758–769`. Do not filter only the current page for the other lists.

---

**B7 — Medium — ticket assignment search ignores the term and starts with no current selection**

**Source:** `A/tickets/[id]/page.tsx:320–327`, `:528–530`, `:441–442`.

Any nonempty search fetches the same first 20 users without passing `userSearch`. Opening clears `selectedAssignees` rather than seeding current assignments. Submitting sends that new array directly.

**Admin sees:** different searches return the same users; existing assignees are unchecked, making accidental removal easy.

**Fix:** use EntityPicker with actual server search and current assignee profile IDs. Show loading, error, and no-results states, and label the action as replacing assignments.

---

**B8 — Medium — language-limit filtering can show unrelated rows or an empty later page**

**Source:** `A/language-limits/page.tsx:69–72`, `:90–91`, `:208`; `src/lib/adminApi.ts:1050`.

The filter resolves codes only from one fetched problem page. A deep-linked code absent from that set resolves to `undefined`, which removes the filter entirely. Changing the selected problem also leaves the current page unchanged.

**Admin sees:** a problem-specific link can show all limits, or selecting a problem from a later page can show no rows.

**Fix:** resolve the requested code directly, use a searchable problem picker, and reset page 1 when the filter changes. Do not silently convert an unresolved code into “all problems.”

---

**B9 — Medium — stale edit state corrupts subsequent Create flows**

- **Configs:** `A/misc-configs/page.tsx:64–69` does not clear `editingConfig`; successful update at `:107` closes without clearing it. Clicking Add after editing can reopen an edit-labelled form and route Save to the previous config at `:291`.
- **Languages:** `A/languages/page.tsx:91–107` does not clear `editingLanguage`. After editing, Add Language can retain the disabled key field because of `:199`.

**Fix:** centralize `openCreate`, `openEdit`, and `close` state transitions; explicitly reset the edit target on create and close.

---

**B10 — Medium — failed reads masquerade as empty data, missing records, or endless loading**

Concrete examples:

| Failure presentation | Source |
|---|---|
| Problem editor keeps “loading” after detail failure | `A/problems/[code]/edit/page.tsx:61` |
| Contest editor keeps “loading” after detail failure | `A/contests/[key]/edit/page.tsx:99` |
| Burst detail keeps skeleton after failure | `A/burst-flags/[id]/page.tsx:78` |
| Name styles keeps “loading” after failure | `A/name-styles/page.tsx:21–22` |
| Organizations says no organizations after failure | `A/organizations/page.tsx:35`, `:79–82` |
| Classes says empty after failure | `A/classes/page.tsx:85–90` |
| Organization requests says empty after failure | `A/organization-requests/page.tsx:38`, `:96–99` |
| Burst list says empty after failure | `A/burst-flags/page.tsx:19`, `:54–55` |
| Participations says no participants after failure | `A/contests/[key]/participations/page.tsx:31`, `:89` |
| Judge/submission/ticket detail reports not found for any failed request | `A/judges/[id]/page.tsx:147`; `A/submissions/[id]/page.tsx:91`; `A/tickets/[id]/page.tsx:413` |

**Fix:** distinguish loading, error, legitimate empty data, and HTTP 404. Use one reusable query-state presentation with Retry and preserve error-specific context.

---

**B11 — Medium — several mutations fail without any admin-facing explanation**

Confirmed examples:

- Contest creation: `A/contests/create/page.tsx:17–24`.
- Contest deletion: `A/contests/page.tsx:64–70`.
- Submission rejudge/abort: `A/submissions/page.tsx:58–70`.
- Test-case save/delete: `A/problems/[code]/data/page.tsx:74–80`, `:125–132`.
- File deletion: `C/problem-data/FilesTab.tsx:32–38`.
- Contest clarification answers: `src/components/contests/ClarificationList.tsx:62–74`.
- Ticket assignment and notes: `A/tickets/[id]/page.tsx:362–391`.

These mutations have no local error rendering or `onError`; `QueryProvider` supplies no global mutation error handler (`src/components/providers/QueryProvider.tsx:7–14`).

**Fix:** adopt a shared admin mutation-error helper with translated fallbacks, retaining operation-specific inline errors where retrying requires the existing form.

---

**B12 — Medium — CRUD dialogs allow repeated requests while saving**

**Source examples:** `A/languages/page.tsx:135–177` and enabled action buttons at `:490`, `:511`, `:531`; `A/taxonomy/page.tsx:135–162` and `:542`.

These async handlers have no pending guard. The same pattern appears in blog, license, redirect, flat-page, config, comment-lock, and language-limit handlers.

**Admin sees:** Save/Delete remains active throughout the request, permitting repeated creation or overlapping mutations.

**Fix:** standardize mutations with pending state; disable relevant controls and show progress until settlement. Keep the dialog open with its draft on error.

---

**B13 — Medium — ticket notes can be overwritten by background refetch**

**Source:** `A/tickets/[id]/page.tsx:311–316`, `:435–438`.

The query function writes fetched notes directly into editable local state on every fetch. Replying, toggling status, or assigning invalidates this same query.

**Admin sees:** an unsaved note draft can revert when another ticket operation finishes.

**Fix:** keep fetching free of form-state side effects. Seed notes once per ticket and update from server only while pristine or after a successful notes save.

---

**B14 — Medium — contest clarification drafts are shared across questions**

**Source:** `src/components/contests/ClarificationList.tsx:33–36`, `:82–85`, `:156`, `:200–212`.

One `answerText` and one `isPublic` state serve every expanded question. Expanding another question does not reset or associate the draft with its original clarification.

**Admin sees:** an answer drafted for one contestant appears under another question and can be submitted there.

**Fix:** store drafts by clarification ID or mount a keyed answer form per clarification. Preserve each draft’s public/private selection.

---

**B15 — Medium — editorial read failures can expose a blank create/edit form**

**Source:** `A/problems/[code]/editorial/page.tsx:39–50`, `:121`.

Lookup failure leaves `existingId` undefined, which becomes `null`, selecting create mode. Detail failure can leave edit mode with initial blank fields. Neither query error blocks editing.

**Fix:** require successful lookup/detail resolution before enabling the form; show retryable errors separately from “no editorial exists.”

Also, clearing publication/expiry fields produces `undefined` at `:109–110`, omitting them from the PATCH. **The request cannot express clearing an existing timestamp.** Add an explicit nullable/clear contract to `SolutionUpdateRequest` and the API, then send it.

---

**B16 — Medium — validation permits ambiguous or silently altered values**

| Case | Source and concrete fix |
|---|---|
| Language-limit minima are not enforced by Save | `A/language-limits/page.tsx:358–370`, `:379`: controls are not submitted through a validating form; handlers validate IDs but not positive finite limits. Validate before mutation or use a real form. |
| New achievement template IDs default to numeric zero | `A/achievements/page.tsx:59–68`: `Number('')` becomes `0`; `submit` sends it at `:144`. Require positive integer IDs/counts for the selected template. |
| Duplicate name-style rank keys silently collapse | `A/name-styles/page.tsx:36–38`: `Object.fromEntries` keeps only the last duplicate; blank keys are silently discarded. Reject duplicate/blank rank keys before Save. |
| Single test upload rejects legitimate empty/whitespace content | `A/problems/[code]/data/page.tsx:168`: trimming both fields conflates valid test bytes with a missing field. Validate deliberate content entry without rewriting its meaning. |

---

**B17 — Medium — stale list requests can overwrite newer filters**

**Source examples:** `A/comments/page.tsx:61–82`, `A/blog-posts/page.tsx:86–113`, `A/taxonomy/page.tsx:78–110`.

These effect-driven requests write results directly into state with no cancellation or response-generation check.

Comments additionally calls `loadComments()` immediately after `setPage(1)` at `:84–87`, issuing a request with the old page; config search does the same at `A/misc-configs/page.tsx:155–158`.

**Admin sees:** a slower earlier request can replace the rows for the current filter/page.

**Fix:** use the existing React Query pattern with page and filters in the query key. Let state changes trigger fetching; remove immediate old-state fetches.

---

**B18 — Low — pagination is not repaired after deleting the final row on a page**

**Source examples:** deletion refreshes at `A/languages/page.tsx:175–180`, `A/licenses/page.tsx:138–143`, `A/redirects/page.tsx:116–121`.

Deleting the last record on the last page refreshes that same now-invalid page.

**Fix:** clamp the page to the last valid page after the new total arrives, centrally where practical.

---

**B19 — Low — several admin messages remain hardcoded English**

Verified examples:

- Clarification validation/errors: `A/problems/[code]/clarifications/page.tsx:61`, `:73`, `:79`.
- Relative clarification timestamps omit the Vietnamese date-fns locale: `:176`.
- Shared confirmation defaults: `U/ConfirmDialog.tsx:76–77`; the component creates a translator at `:86` but does not use it for those defaults.
- Default close accessible name: `U/Dialog.tsx:208`.

**Fix:** translate the shared defaults centrally and use locale-aware relative dates. Keep technical identifiers and content-language names distinct from untranslated interface messages.

**3. Findings not supported strongly enough to attribute**

- The supplied `pages.json` contains React #418 errors, but it provides no component stack or mismatching markup. **A specific source cause is not established by this review.** I have not attributed these errors to a date, theme, or dialog implementation without proof.
- Generic `net::ERR_FAILED` messages do not identify a failing resource. They are insufficient evidence of a broken admin API; recorded `apiErrors` are empty.
- A `noDialog` miss alone does not establish missing confirmation, particularly where an earlier custom overlay or asynchronous detail request remains active.
- The earlier source-only report’s nested-clone, drawer, phone editor, and responsive-grid claims must not be carried forward unchanged. Current source includes those later repairs.

**4. Top 10 fixes, highest impact first**

| Rank | Fix |
|---:|---|
| **1** | Repair test-case draft initialization, textarea binding, Save payload, and content-cache invalidation — **B1**. |
| **2** | Confirm batch replacement of all test data before uploading — **B2**. |
| **3** | Repair shared focus enumeration, empty/loading states, opener capture, and unmount restoration — **D2–D4**. |
| **4** | Confirm judge Disable/Block, authentication-factor removal, and disqualification — **B3–B5**. |
| **5** | Generate accessible title/description IDs in shared Dialog — **D1**, fixing all 58 unnamed captures centrally. |
| **6** | Migrate the five custom overlays and add topmost-dialog coordination — **D5–D6**. |
| **7** | Wire the four dead search boxes and replace ticket assignment search with a correctly seeded EntityPicker — **B6–B7**. |
| **8** | Standardize error/loading/empty states and mutation failures; block blank editorial forms after failed reads — **B10–B11, B15**. |
| **9** | Repair stale form/request state: Create-after-Edit targets, ticket notes, clarification drafts, and list response races — **B9, B13–B14, B17**. |
| **10** | Finish shared phone control sizing and field associations: Switch, EntityPicker removal, clone footer buttons, announcement and translation labels — dialog sizing/label table above. |