# UX review of 2026-12-30

Done in a browser on the local stack, in Vietnamese, at 1280x800 and 375x812, as each audience. Clicks are counted from the home page.

| Goal | Before | Aim |
|---|---|---|
| Start a timed mock exam, finish it, see the score | 4 + 2 clicks | same, good |
| First problem of a topic | 4 clicks | 4 |
| Next problem of the topic after a correct answer | 4 clicks, the filter is lost | 1 |
| Find the beginner course | no link | 1 |
| Request an organization | 3 clicks, 3 fields | same, good |
| Return to the approved organization | 4 clicks, if you guess it | 2-3 |
| Manage it, let pupils in | page fails | 3 |
| Suggest a problem | 3 clicks, 3 fields | same, good |
| Follow a suggestion up | 1-3 clicks | 2 |
| Review a suggestion | 2 clicks | same, good |
| Create a problem with tests and publish it | about 10 clicks, 4 pages | about 6 |
| Create a contest | 5 needed fields among about 40, 4,600 px | the needed ones first |
| Find a user | 1 click, 1 field | same, good |

| # | Finding | Now |
|---|---|---|
| F1 | "Manage organization" fails when no request waits | Story 1 |
| F2 | The owner cannot find the organization again; its page tells them to join | Story 1 |
| F3 | The owner cannot create problems, contests or classes, and no page says why | Story 1: explained; the permission is the site owner's decision |
| F4 | The approval says the owner can list the organization, the site refuses, the form hangs | Story 1 |
| F5 | Requests to join are not announced; no way to invite; reason hidden, icon-only buttons | Story 1 |
| F6 | A new problem seems to vanish; its tests are behind an unnamed icon | Story 4 |
| F7 | A new problem allows no language; groups have internal names; 100 points by default | Story 4, except the points |
| F8 | Sign-in errors are in English, without a next step | Story 2 |
| F9 | Filters of the problem list are lost on "back" | Story 3 |
| F10 | No next step after a verdict | Story 3 |
| F11 | Nothing tells a newcomer where to start | Story 2 |
| F12 | The contest form hides the essentials; inside an organization the button says "update" | Story 4 |
| F13 | Nobody says that a new contest is hidden | Story 4 |
| F14 | Texts overlap in the contest list on a phone | Story 3 |
| F15 | Five icon-only actions per user, dangerous beside harmless | Story 4 |
| F16 | The reply to a request for help is at the very bottom | Story 4 |
| F17, F18 | Support has three names and a pale icon | Story 2 |
| F19 | "My suggestions" is hard to find | Story 5 |
| F20 | English words and formatting marks on the Vietnamese site | Story 2 |
| F21 | No message when a filter finds nothing | Story 3 |
| F22 | "Score 1/5" above "0.2/1 points" | Story 2 |
| F23 | A mock exam shows old solved marks as progress | Story 3 |
| F24 | "Submit exam" beside "Submit" | Story 3 |
| F25 | Icons with rotated text beside a problem | not changed, see spec |

Not checked: a live contest, answering a clarification, mail, admin forms on a phone, screen readers.
