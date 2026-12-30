# Research

**What the waiting area reads**
- Decision: one endpoint, `GET /api/me/organizations/pending`, with invitations, organization requests and requests to join.
- Rationale: the area appears once and complete, and its emptiness is known from one answer.
- Alternatives: adding it to `GET /api/user/me`, which every page loads; three endpoints, which make the page jump.

**Closed organization requests**
- Decision: the same answer carries them in a list of their own, and the page shows them on demand.
- Rationale: a person has a handful at most, because the number that may wait is limited. A second paged endpoint would serve nobody.

**Where "My suggestions" lives**
- Decision: `/suggest/mine`.
- Rationale: it stays in the section that already loads the texts, and `/suggest/<number>` cannot collide with it. The form keeps its address.
- Alternatives: tabs on `/suggest`, which keep the form and the list one page and make the address ambiguous; the profile, which is public.

**Keeping organization requests out of the list**
- Decision: `GET /api/suggestions?organizations=false`; without the parameter the answer keeps all kinds.
- Rationale: other clients use the endpoint, and paging has to happen after the filter.

**Splitting the count of unseen answers**
- Decision: an unread answer belongs to organizations if it leads to an organization, or to a suggestion of the viewer whose kind is an organization.
- Rationale: notifications hold no kind. Those that exist already are split correctly too, without a change to stored data.

**An unseen answer about the right to create problems**
- Decision: it stays counted at the organization, for all of its administrators. The sender's request is marked as unseen but not counted again.

**Numbers beside the lists of requests**
- Decision: the answer with the open list carries the numbers of all lists.
- Rationale: list and numbers come from the same moment and need no second request.
