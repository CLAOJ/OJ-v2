# Research: Easier for Learners, Teachers and Older Administrators

- **R1 Filters in the address.** Written with `history.replaceState`, which `useSearchParams` follows without asking the server for the page again; `router.replace` would render the list on the server on every change. Only values that differ from the default are written, so the plain address stays the cached one. The page must not take its own writing for a visitor's navigation, or it would undo what is being typed.
- **R2 The next problem.** The list a problem was opened from is kept in `sessionStorage`: address, name, and the problems in order with their solved mark. It is per tab, needs no request and no new route. Rejected: a route that picks a similar problem, as "similar" would need rules nobody asked for.
- **R3 Row menu.** The tables scroll sideways and would cut a menu off, so it is rendered into the page body and placed by the button. No menu component exists yet, and one small one is less than a new dependency.
- **R4 Locked organization fields.** The API already accepts unchanged values, so the form keeps sending all fields.
- **R5 Folded parts of the contest form** use `<details>`; their fields stay in the form. When checking fails, all are opened so that the browser can focus the field.
- **R6 Undated problems first.** Sorted by date, newest first, MariaDB puts problems without a date last. Those are new or unfinished, so the admin list puts them first. The public list is not touched.
- **R7 First lesson.** `GET /lessons` already gives a guest the course; the home page asks for it once and shows the first lesson.
