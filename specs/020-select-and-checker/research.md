# Research: Select Boxes, Checker Settings, Judging Again, PDF Statements

Read in the code of `main` at `08849319`, and in the judge image `ghcr.io/claoj/claoj-judge:latest`, on 2027-01-02. Trials of the select box ran in Chromium 159, WebKit 27.2 (Linux build) and Firefox 157.

## Select boxes

### R1. The browser's own box, redrawn with CSS

**Decision**: every box stays a `<select>`. One component, `components/ui/Select.tsx`, and one block of CSS with `appearance: base-select` and `::picker(select)` draw box and list. No library.

**Why**: the site has 95 boxes, 42 raw `<select>` and 53 `<Select>` (one of the raw ones is inside `Select` itself). All keep their values, `onChange`, `register`, labels and tests, which is FR-015 without effort. Keyboard, first letters, screen readers and forms sent before the script loads come from the browser.

| | Redrawn `<select>` | Radix Select | Base UI Select |
|---|---|---|---|
| New dependency | none | one | one |
| Work for 95 places | swap the tag, 42 places | rewrite all 95 and their tests | rewrite all 95 and their tests |
| Empty value, as in 30 filters | works | not allowed for an entry | works |
| `register` of the forms | works | needs a wrapper | needs a wrapper |
| Look in Firefox | list of the system | look of the site | look of the site |

**Tried**: Chromium and WebKit draw the list in the page, over a box with `overflow: hidden`, above the field when there is no room below, no wider than a screen of 375 px, with long entries wrapped. Keys and `selectOption` work. Escape closes the list and not the dialog around it in Chromium.

**Support** (caniuse): Chrome and Edge from 135, Safari on Mac and iPhone from 27.0. Firefox has it off: there the box has the look of the site, and the list is the system's, dark in dark mode through `color-scheme`. SC-005 allows this.

**Not known**: an iPhone was not tried. If Safari there opens the list of the system, choosing works and the look differs.

### R2. Details found in the trial

- No `<button><selectedcontent>` inside the box: frameworks that render on the server can stumble over it. The box shows the chosen text by itself.
- Chromium does not put "…" after a long text in the box and lets it run under the arrow. The arrow gets a background of the box, so the text ends before it.
- The list needs `max-width: calc(100vw - 16px)` and `min-width: anchor-size(width)`; otherwise a long entry makes it wider than the phone.
- The mark of the present choice (✓) is drawn by the browser.
- The effect is a transition of `opacity` and `translate`, 150 ms, `none` under `prefers-reduced-motion`.

### R3. Keeping it that way

**Decision**: a Jest test reads `src/**/*.tsx` and fails on `<select` outside `ui/Select.tsx`.

**Why**: ESLint only advises here and `ui:check` fails already with 13 old hits, so neither stops anything. Jest does.

## Checker settings

### R4. What the judge takes

| Type | Options that count | Field |
|---|---|---|
| `floats`, `floatsabs`, `floatsrel` | `precision`, 6 | decimal places, 0 to 18 |
| `sorted` | `split_on`: `lines`, `whitespace` | "Sắp xếp theo": dòng, từ |
| `identical` | `pe_allowed`, true | "Báo riêng khi chỉ sai khoảng trắng" |
| `rstripped` | `filter_new_line`, false | "Bỏ qua dòng trống" |
| `bridged` | `lang`, CPP17; `type`, default | language, kind |
| others | none | |

`error_mode` of `floats` is the same as choosing `floatsabs` or `floatsrel`. It gets no field and counts as an unknown option, which is kept. So are `flags`, `time_limit`, `memory_limit`, `args_format_string` and the others of `bridged`.

Kinds are those of `dmoj/contrib`: testlib, default, themis, cms, coci, peg.

### R5. Languages

**Decision**: a list in `claoj/problemdata/grading.go`, sent with the problem data, so that page and server have one.

| File | Languages |
|---|---|
| `.cpp`, `.cc` | CPP17 (first), CPP20, CPP23, CPP14, CPP11, CPP03 |
| `.c` | C11, C |
| `.pas` | PAS |
| `.java` | none: tried on the real judge, its second use in one judge process ends in an internal error |
| kinds of an interactor | testlib, default, coci; the others do not say how an interactor is started |
| `.py`, interactor | PY3 |
| `.py`, checker | none: it runs inside the judge, which ignores language and kind |

**Why**: the judge image has a runtime for each. What judges report at the moment is not used: a judge that is switched off would empty the list. A stored language outside the list shows as "(không còn hỗ trợ)" and is kept.

A `.py` interactor with today's default, CPP17, is given to the C++ compiler and fails. PY3 repairs that; it has to be tried on the judge.

### R6. Keeping what is there

**Decision**: a pure module `lib/graderArgs.ts` reads the JSON into fields and the rest, and writes it back. With nothing changed in the options it sends the stored text, byte for byte. Each checker type keeps its own options until the page is saved, so changing back brings them back. Text in the advanced box that is not a JSON object changes nothing else and blocks saving.

**Server**: it checks `lang`, `type`, `precision`, `split_on`, `pe_allowed` and `filter_new_line` only when their value differs from the stored one, so an old problem can always be saved. The rules for organizations stay.

Saving without a new file does not touch the file, so a program from a package stays as it is (FR-008).

## Judging again

### R7. When a result counts

A run holds a fingerprint of language, limits and the judge's folder; the state is "outdated" when that differs now. Tests that change while a run is going make it outdated too. This exists. Three gaps were found:

1. **Saving the checker** refreshes the tests on the page but not the problem, so bar and warning stay as they were until the next load.
2. **Tests that did not reach the judges** (`.sync-error`) leave the folder unchanged, so "Đạt" stays although the saved tests are other ones.
   **Decision**: with a sync error the state is outdated. "Chấm lại" hands the tests over first; if that fails it answers 409 `tests_not_synced` and judges nothing.
3. **A change that is undone** does not bring the old result back, because the zip and the checker count by the time of writing.
   **Decision**: zips count by name, size and checksum of their entries, and program files by their content; other files as today. Read values are kept in memory by path, time and size, as `HasTests` does; that is a cache and no shared state.

**Results from before**: new fingerprints start with `2:` and are cut to the 64 characters of the column. One without it is compared in the old way, so the release makes no result outdated.

### R8. The warning

**Decision**: `NextStep` gets the button "Chấm lại" in state outdated. It calls the existing `POST …/solutions/run` without ids, which means all codes. While the state is running, it asks for the codes every 1.5 s, under the query that the part "Code mẫu" has, and then loads the problem again. In the part "Công bố", where the strip does not show, the same button stands in its remark.

The problem's answer gets `failed_checks`, the names of check codes that did not do what is expected, only while the sample code is "ok". The warning names them, and publishing asks with that reason too.

A check code that was never judged, or is outdated while the sample code is not, stays a remark of the publish check, as today.

## PDF statement

### R9. Two steps behind one press

**Decision**: the page creates the problem and then sends the file. For a stored problem it sends the file first and then the fields.

**Why**: the file goes straight from the browser to the bucket, which needs the code of the problem. For a stored problem this order keeps a public problem from being without a statement, and a changed code finds the new file, because renaming copies it.

What failed stays as unsaved: the file, or the fields. After a new problem was made, the page shows "Bài đã được tạo, nhưng chưa tải được PDF" with "Gửi lại" and "Mở bài", and does not create it again. Until the file is there the problem is hidden and lacks a statement, as `pdf_later` does today.

### R10. Never without a file

Found today: on disk a new file is written over the old one in place, and a failed database update then deletes it. In the bucket the old one is deleted at once, so links handed out in the last 5 minutes break.

**Decision**: each upload gets a name of its own, on disk as in the bucket. The row is changed, and the old file goes 10 minutes later through an asynq task, which first looks whether the problem uses it again. Without Redis the old file stays; it does no harm.

### R11. Taking the PDF away

**Decision**: with the fields, as `pdf_url: ""`, in one transaction. Who edits for an organization or fills in a draft may send only this value; an address stays for site staff. They can delete the PDF today, so nobody gets a new right. The server refuses it when no text is left (`statement_missing`). `DELETE …/pdf` stays for claoj-mcp; it clears the row before it deletes the file.

### R12. Checks

The page reads the first bytes (`%PDF-`) and the size, 20 MB, when a file is chosen. The server has both checks for the bucket, and gets them for the other way in, where the size is not checked today. The address that hands out a PDF from disk refuses more than 10 MB today; it takes 20 MB too, and streams the file.

### R13. Preview

`PdfStatementViewer` shows a chosen file as well as a stored one. A file with a password, or a broken one, gives "Không xem trước được" and can still be used.
