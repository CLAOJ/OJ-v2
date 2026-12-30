# Feature Specification: Exam Library

**Feature Branch**: none created by this spec

**Created**: 2026-12-29

**Status**: Draft

**Input**: User description: "Exam library (phase 1 only): public /exams list and /exams/[slug] pages, "part of this exam" links on problem pages, admin editor, exam suggestions from existing problem names for admin confirmation, accent- and word-order-insensitive search, filters that only offer values with results, merged provinces, solved progress, difficulty, editorial availability, topics behind a spoiler. Timed mock exams and the learning loop are out of scope."

Students prepare for real exams: HSG, chuyên Tin entrance (TS10), Olympic 30/4, Tin học trẻ. CLAOJ holds about 290 public problems from such exams, but only as single problems whose names say where they came from. This feature puts them back together as exams that people can find, open and work through. The idea comes from ClueOJ's exam library; none of its statements, tests or data are used.

"Exam" means one paper sat by one group of contestants: one round, table (bảng) or grade (khối). Days (ngày, buổi) of the same paper are parts of one exam.

## Clarifications

### Session 2026-12-29

- Q: Is each round, table or grade of a competition its own exam? → A: Yes. Only days of the same paper are grouped inside one exam.
- Q: How does an exam appear when CLAOJ has only some of its problems? → A: Editors enter the original number of problems, and visitors see, for example, "2 of 5 problems available".
- Q: Do the people who prepare exams also publish them? → A: No, there are two permissions. Editors prepare drafts; publishers also publish, change published exams, delete exams and manage categories.
- Q: Does filtering by a merged province include the former ones? → A: Yes. Tây Ninh includes Long An, and Long An stays as a choice of its own.
- Q: When does a problem page hide its exams during a contest? → A: Only while the student is currently in a contest that contains the problem. They return when the student leaves or their time ends.

"Editor" below means someone with either permission, and "publisher" someone with the second one.

## User Scenarios & Testing *(mandatory)*

### User Story 1 - Find an exam and work through it (Priority: P1)

A student preparing for the TS10 exam opens the library, picks "Tuyển sinh 10", chooses an exam and sees its problems in order. From there they open and solve each one as usual.

**Why this priority**: This is the feature. Everything else adds to it.

**Independent Test**: With a few published exams, go from the library to a problem of one exam without signing in.

**Acceptance Scenarios**:

1. **Given** published exams in several categories, **When** a visitor opens the library, **Then** they see each category that has exams, with its number of exams and range of years.
2. **Given** the library, **When** the visitor chooses a category, **Then** its exams are listed with name, year, place and number of problems, newest first.
3. **Given** an exam of two days, **When** the visitor opens it, **Then** the problems are in exam order, under a heading for each day.
4. **Given** an exam page opened from a filtered list, **When** the visitor goes back, **Then** the same filters and page of the list are shown.
5. **Given** an exam that had five problems, of which CLAOJ has two, **When** a visitor sees it in the list or opens it, **Then** it says that 2 of 5 problems are available.
6. **Given** a list with filters, **When** its address is shared, **Then** the other person sees the same filters applied.

---

### User Story 2 - Build the library from problems already here (Priority: P1)

An exam editor opens a list of suggested exams, worked out from the names of existing problems. They check one, correct it if needed, and confirm it. Nothing reaches visitors without this step.

**Why this priority**: Without exams the library is empty, and typing in some 70 by hand is slow and error-prone.

**Independent Test**: With problems named "TS10 Đắk Lắk 2023 - Bài 1" to "Bài 5", open the suggestions, confirm the exam, and see it with five problems in order.

**Acceptance Scenarios**:

1. **Given** those five problems in no exam, **When** the editor opens the suggestions, **Then** one exam is suggested with its name, category, year 2023, place Đắk Lắk and the five problems in order.
2. **Given** a suggestion, **When** the editor changes any field or problem and confirms, **Then** the exam is saved with those changes as a draft. A publisher may publish it in the same step.
3. **Given** a suggestion the editor dismisses, **When** they return later, **Then** it is not suggested again unless they bring it back or another problem joins it.
4. **Given** a new problem "TS10 Đắk Lắk 2023 - Bài 6" and an exam already made from the others, **When** the editor opens the suggestions, **Then** adding it to that exam is suggested, not a second exam.
5. **Given** problems in an exam group whose names fit no exam, such as "Di cư", **Then** they are listed separately so that the editor can place them by hand.

---

### User Story 3 - Create and maintain exams (Priority: P1)

An exam editor creates an exam that the suggestions do not cover, fixes a wrong year, reorders problems and splits them into days. A publisher checks it and publishes it, and can change or unpublish it later.

**Why this priority**: Suggestions will be wrong or incomplete in some cases, and new exams come every season.

**Independent Test**: Create, edit, publish, unpublish and delete an exam in the admin area.

**Acceptance Scenarios**:

1. **Given** an editor, **When** they create an exam with name, category, year and problems, **Then** it is a draft that visitors cannot find or open until it is published.
2. **Given** a published exam, **When** a publisher reorders its problems or moves them between days, **Then** visitors see the new order.
3. **Given** an exam that includes a problem which is not public, **When** the editor opens it, **Then** that problem is marked as not visible to the public.
4. **Given** two editors with the same exam open, **When** both save, **Then** the second is told that the exam has changed, and keeps what they typed.
5. **Given** a user with neither permission, **When** they try to open or use any of this, **Then** they are refused.
6. **Given** an editor who is not a publisher, **When** they open a published exam, **Then** they can read it but not change it, and any attempt to change, publish, unpublish or delete an exam is refused.
7. **Given** drafts that wait to be published, **When** a publisher opens the list of exams, **Then** they can show only the drafts.

---

### User Story 4 - Search and filter that find what is there (Priority: P2)

A student types "hsg9 hai phong" on a phone without Vietnamese accents and finds "HSG9 Hải Phòng 2026". Filters never lead to an empty list.

**Why this priority**: With 70 or more exams, browsing by category still works; search makes it quick.

**Independent Test**: Run the searches in the table of FR-012 against known exams.

**Acceptance Scenarios**:

1. **Given** the exam "TS10 Đắk Lắk 2023", **When** a visitor searches "dak lak ts10", **Then** it is found.
2. **Given** category "Olympic 30/4" is chosen, **When** the visitor opens the year filter, **Then** it lists only years that have such an exam, each with its number of exams.
3. **Given** exams of Long An before the merger, **When** the visitor filters by Tây Ninh, **Then** they are included, still named Long An. **When** they filter by Long An, **Then** only the exams of Long An are shown.
4. **Given** a search with no result, **Then** the page says so and offers to clear the search or the filters.

---

### User Story 5 - See progress and what to expect (Priority: P2)

A signed-in student sees how many problems of each exam they have solved. On the exam page they also see how hard each problem is and whether it has an editorial. Topics stay hidden until they ask, because knowing them spoils the exercise.

**Why this priority**: It tells a student which exam to take next and lets them carry on where they stopped.

**Independent Test**: Solve two of four problems of an exam and compare the list and exam page with the problem list.

**Acceptance Scenarios**:

1. **Given** a student who solved two of four problems, **When** they open the list or the exam, **Then** it shows 2/4, and the exam page marks which two.
2. **Given** a problem attempted but not solved, **Then** the exam page marks it as attempted.
3. **Given** an exam page, **When** it opens, **Then** topics are hidden, with a button that shows them. The page does not reveal them in any other way.
4. **Given** a visitor who is not signed in, **Then** no progress is shown, and the rest of the page is the same.
5. **Given** a problem with a published editorial, **Then** the exam page links to it once the visitor ticks "Show editorials".

---

### User Story 6 - Go from a problem to its exam (Priority: P2)

A student who reaches a problem from search or the problem list sees that it belongs to an exam and moves to the other problems of that exam.

**Why this priority**: Most visitors arrive on problem pages, so this is how they discover the library.

**Independent Test**: Open a problem that is in a published exam and follow the links.

**Acceptance Scenarios**:

1. **Given** a problem in a published exam, **When** a visitor opens it, **Then** they see the exam's name, linked, and links to its other problems, with the current one marked.
2. **Given** a problem in two published exams, **Then** both are shown.
3. **Given** a problem only in a draft exam, **Then** nothing is shown.
4. **Given** a student who is currently in a contest that contains the problem, **When** they open it, **Then** no exam is shown. **When** they leave the contest or their time ends, **Then** the exam is shown again.

### Edge Cases

- **A problem of the exam is not visible to the viewer**: it is left out, and nothing says it exists. Counts and progress cover only problems the viewer may see.
- **No problem of a published exam is visible to the viewer**: the exam is missing from lists, counts and filters, and its address answers as if it did not exist.
- **A problem is deleted**: it leaves its exams; the exams stay. If the original number of problems is known, the exam now shows as incomplete.
- **The original number of problems is unknown**: it is left empty, and nothing is said about completeness.
- **A problem's code or name changes**: the exam follows it.
- **The same problem in two tables** (Bảng A and Bảng B): allowed. The same problem twice in one exam is refused.
- **Two exams would get the same address**: saving is refused with a message, and nothing typed is lost.
- **A published exam's address changes**: the old address leads to the new one.
- **An exam has no place**, such as a national one: its scope is national or international, and place filters do not list it.
- **An exam's exact date is unknown**: only the year is shown.
- **A category that has exams is deleted**: refused, with the number of exams that use it.
- **The list cannot be loaded**: the page says so and offers to try again.

## Requirements *(mandatory)*

### Functional Requirements

**Library and exam page**

- **FR-001**: Visitors MUST be able to browse published exams at `/exams` and open one at `/exams/[slug]`, without signing in.
- **FR-002**: The library MUST show each category that has exams, with their number and first and last year.
- **FR-003**: The list MUST be split into pages and ordered by year, newest first, then by date where known, then by name.
- **FR-004**: An exam page MUST show the name, category, year and problems in exam order, and, where known, the date, place, duration, source and a short note. Problems of an exam with several days MUST be grouped by day.
- **FR-037**: When an exam's original number of problems is known and higher than the number the viewer may see, the list and the exam page MUST show both, as in "2 of 5 problems available". This MUST read the same whether a problem is missing from CLAOJ or not visible to the viewer. Progress still counts only the problems the viewer may see.
- **FR-038**: The original number of problems MUST NOT be lower than the number of problems in the exam. The editor MUST show which exams have no original number yet.
- **FR-005**: The search text, filters and page of the list MUST be part of its address.
- **FR-006**: The library MUST be reachable from the main navigation, and published exams MUST be findable by search engines.

**Visibility**

- **FR-007**: Whether a viewer sees a problem MUST follow the rules the site already has. Exams MUST NOT widen or narrow them.
- **FR-008**: Names, codes, topics and numbers of problems that a viewer may not see MUST NOT appear in lists, exam pages, search, filters, counts or problem pages.
- **FR-009**: To anyone who is not an exam editor, a draft MUST look exactly like an exam that does not exist.
- **FR-010**: Pages shared between visitors MUST NOT hold one viewer's progress or extra access.

**Search and filters**

- **FR-011**: Visitors MUST be able to filter by category, year and place, and combine these with a search.
- **FR-012**: Search MUST ignore case, Vietnamese accents (including đ/d) and the order of words. An exam matches when every word typed starts a word in its name, category, year or place. Examples for "HSG9 Hải Phòng 2026":

  | Search | Found |
  |---|---|
  | `Hải Phòng` | yes |
  | `hai phong hsg9` | yes |
  | `HSG9 2026` | yes |
  | `hai ph` | yes |
  | `hsg9 2025` | no |

- **FR-013**: Each filter MUST offer only values that give at least one exam with the current search and other filters, with the number of exams. A value already chosen MUST stay visible so that it can be cleared.
- **FR-014**: Places MUST follow the provinces in force since 1 July 2025, and keep the former ones. An exam keeps the province that held it. Filtering by a present province MUST include exams of the provinces merged into it; filtering by a former province MUST show only its own.
- **FR-015**: The merged provinces are:

  | Present | Also includes | Present | Also includes |
  |---|---|---|---|
  | An Giang | Kiên Giang | Khánh Hòa | Ninh Thuận |
  | Bắc Ninh | Bắc Giang | Lâm Đồng | Đắk Nông, Bình Thuận |
  | Cà Mau | Bạc Liêu | Lào Cai | Yên Bái |
  | Cần Thơ | Sóc Trăng, Hậu Giang | Ninh Bình | Hà Nam, Nam Định |
  | Đà Nẵng | Quảng Nam | Phú Thọ | Hòa Bình, Vĩnh Phúc |
  | Đắk Lắk | Phú Yên | Quảng Ngãi | Kon Tum |
  | Đồng Nai | Bình Phước | Quảng Trị | Quảng Bình |
  | Đồng Tháp | Tiền Giang | Tây Ninh | Long An |
  | Gia Lai | Bình Định | Thái Nguyên | Bắc Kạn |
  | Hải Phòng | Hải Dương | TP. Hồ Chí Minh | Bình Dương, Bà Rịa - Vũng Tàu |
  | Hưng Yên | Thái Bình | Tuyên Quang | Hà Giang |
  | | | Vĩnh Long | Bến Tre, Trà Vinh |

  Unchanged: Cao Bằng, Điện Biên, Hà Nội, Hà Tĩnh, Huế, Lai Châu, Lạng Sơn, Nghệ An, Quảng Ninh, Sơn La, Thanh Hóa.

**Progress, difficulty, editorials and topics**

- **FR-016**: Signed-in users MUST see solved and total problems for each exam, in the list and on the exam page, and on the exam page the state of each problem: solved, attempted or not tried. "Solved" MUST mean the same as in the problem list.
- **FR-017**: The exam page MUST show, each on request, a problem's acceptance rate with its number of solvers, and its points. Both start hidden on every visit; the acceptance rate can also be shown during a mock exam. The list MUST show, on request, the lowest and highest points in each exam. Points start hidden, as on the problem list, because they hint at the difficulty. No new measure of difficulty is introduced.
- **FR-018**: The exam page MUST link to a problem's editorial when it is published and the viewer may read it. The links stay hidden on every visit until the visitor ticks "Show editorials", a choice that is offered only when the exam has such an editorial.
- **FR-019**: Topics MUST be hidden when the exam page opens and shown only after the viewer asks. The page MUST say, before that, that they may give away the solution.

**Problem pages**

- **FR-020**: A problem page MUST name and link every published exam that contains the problem, and link to that exam's other problems in order.
- **FR-021**: This MUST NOT be shown while the viewer is currently in a contest that contains the problem, virtual participation included. It MUST be shown again once they leave or their time ends. Other visitors are not affected.

**Administration**

- **FR-022**: There MUST be two new permissions, checked by the server for every action. Superusers have both.
  - **Edit exams**: see all exams, create and change drafts, and confirm, dismiss and bring back suggestions.
  - **Publish exams**: all of that, and publish, unpublish, change published exams, delete exams and manage categories.
- **FR-023**: Exams MUST be created, changed, published, unpublished and deleted under these permissions. Deleting an exam MUST ask for confirmation and MUST NOT delete or change its problems.
- **FR-024**: Name, address, category and year MUST be required. Date, place, duration, source, note and original number of problems are optional. An exam MUST have at least one problem to be published. The editor MUST warn when the date is in another year than the exam, and still save it.
- **FR-025**: Editors MUST be able to add problems by code or name, remove and reorder them, and assign them to days. They MUST only be able to add problems they may see themselves.
- **FR-026**: Publishers MUST be able to add, rename, reorder and delete categories. Deleting one that is in use MUST be refused.
- **FR-027**: A failed save MUST change nothing, name the field at fault and keep what was typed. A save based on an outdated copy MUST be refused.
- **FR-028**: Creating, changing, publishing, unpublishing and deleting exams MUST appear in the audit log.

**Suggestions**

- **FR-029**: The system MUST suggest exams by grouping problems whose names share the same exam and year, and fill in the name, category, year, place, days and order as far as the names allow. What it cannot tell MUST be left empty, not guessed.
- **FR-030**: Rounds, tables and grades (Vòng, Bảng, Khối) MUST give separate exams; days (Ngày, Buổi) MUST give parts of one exam. Differences in case, accents, dashes and spaces MUST NOT split an exam.
- **FR-031**: A suggestion MUST NOT create or change an exam until an editor confirms it. Suggestions MUST NOT rename or change problems.
- **FR-032**: Problems already in an exam MUST NOT be suggested for a new one. A new problem that fits an existing exam MUST be suggested as an addition to it. Confirming an addition to a published exam MUST need the publish permission.
- **FR-033**: Editors MUST be able to dismiss a suggestion and bring it back.
- **FR-034**: Problems from exam groups that fit no suggestion and are in no exam MUST be listed. Suggestions and this list MUST hold only problems the editor may see.

**Everywhere**

- **FR-035**: All texts MUST be available in natural Vietnamese and English. Exam names are shown as entered.
- **FR-036**: All pages, including the editor, MUST be usable on a phone and in light and dark mode, and MUST handle loading, empty and failed states.

### Key Entities

- **Exam**: one paper sat by one group of contestants. Has a name, address, category, year, status (draft or published), and optionally a date, scope, place, duration, source, note and original number of problems.
- **Exam problem**: a problem's position in an exam, and its day if there are several. A problem can be in several exams.
- **Exam category**: a kind of exam, such as TS10 or Olympic 30/4, with a name and a position in the library.
- **Place**: a present or former province. A former one belongs to the present one it was merged into.
- **Exam suggestion**: a possible exam, or an addition to one, worked out from problem names. Open or dismissed.

## Success Criteria *(mandatory)*

### Measurable Outcomes

- **SC-001**: At launch, at least 60 exams are published, all from problems already on CLAOJ.
- **SC-002**: At least 85% of the problems in today's exam groups get a suggestion, and an editor can go through all suggestions in one working day.
- **SC-003**: A visitor who knows an exam's category, place and year reaches its first problem from the home page in under 30 seconds, on a phone.
- **SC-004**: Every exam is found by its full name typed without accents and with its words in any order.
- **SC-005**: No filter value offered by the page leads to an empty list.
- **SC-006**: In tests as a guest, an ordinary user, an organization member, an editor and a publisher, no response reveals a draft exam or a problem that the viewer may not see.
- **SC-007**: Solved marks and counts match the problem list for every exam and test user.
- **SC-008**: With 1,000 exams, the list, a search and an exam page each appear within one second on an ordinary connection.

## Assumptions

What was found on 2026-12-29:

- The eight exam groups on the live site (HSG Tỉnh, OLP 30/4, THT Tỉnh, Trại hè, Trại hè Hùng Vương, Trại hè Phương Nam, Trại đông, Tuyển sinh 10) hold 290 public problems. A rough grouping by name placed 265 of them (91%) in 76 exams, about 60 of which have three or more problems.
- The table in FR-015 was written from general knowledge. Check it against the National Assembly's resolution on the merger before release.

Chosen as defaults:

- The Vietnamese name of the library is "Đề thi".
- Starting categories: Tuyển sinh 10, HSG THCS, HSG THPT cấp tỉnh, HSG quốc gia, Olympic 30/4, Tin học trẻ, Trại hè and Trại đông. Publishers can change them.
- The year is the one in the exam's official name, even when it was held late in the year before.
- A publisher may publish their own drafts; a second person is not required.
- A problem keeps its group, name and code. The groups on the problem list stay.
- Problem pages keep showing topics as they do today. Only the exam page hides them.
- Exams do not affect points, ratings, streaks, achievements or contribution points.
- Exams hold only content that CLAOJ wrote or may publish.

Out of scope:

- Timed mock exams, hidden results, scores per exam and medal cutoffs (phase 2).
- Links between exams and lesson tracks, suggested lessons, exams suggested by users, and exams assigned to a class (phase 3).
- Adding new problems, statements or tests; copying anything from other sites.
- Exams that are private to an organization.
- Turning existing contests into exams automatically.
