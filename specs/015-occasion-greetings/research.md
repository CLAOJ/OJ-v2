# Research: Occasion Greetings on Accepted Submissions

## Where the greetings are kept

- **Decision**: a `greetings` object in the JSON of `site_theme`, holding only texts that differ from the default. An empty text is stored and means "none".
- **Rationale**: saved together with the schedule in one row (FR-014); an unchanged default follows later releases (FR-013).
- **Rejected**: a table (a second save and a second source for one page); storing all texts (freezes today's defaults).

## Reading damaged values

- **Decision**: greetings are read leniently and checked apart from `validate`, whose refusal throws the whole config away. A bad text falls back to its default. When saving, the same check refuses.
- **Rationale**: FR-011 and FR-017.

## How the page learns the greeting

- **Decision**: `GET /api/site-theme` also answers the greetings of the two themes it names. `submission/[id]/page.tsx` works out the reader's theme with the function the layout uses, moved to `lib/visitorTheme.ts`, and passes theme and greeting on.
- **Rationale**: nothing else grows and no cache key changes. Logged-out visitors share this page for 15 seconds, and the theme, language, session and occasions choice are all in the cache key already.
- **Rejected**: a context in the layout (every page would carry it); a request from the browser (the badge would change after loading).

## The normal look

- **Decision**: both labels are in the page. `[data-season]` on `<html>` decides in the style sheet which one is displayed, as it does for the logo's pictures.
- **Rationale**: the choice is in `localStorage`, unknown to the server. The script in `<head>` removes the attribute before anything is painted and the theme button changes it at once, so there is no flash and no second rule (FR-005). `display: none` also hides a label from screen readers.
- **Rejected**: `useSeasonalEffects` in the badge: it does not know the choice until hydration, so the badge would change while loading.

## Length

- **Decision**: 40 code points after trimming, counted the same way in Go (runes) and in the browser (`[...text]`). Letters, marks, digits, punctuation, symbols, spaces and the joiner of emoji are allowed; control characters and line breaks are not.
