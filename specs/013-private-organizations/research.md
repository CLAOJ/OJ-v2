# Research: Private Organizations and Paused Requests

## R1. Where the settings live

**Decision**: four columns in `organization_setting` (v2). While private, v1's `is_unlisted` is 1 and `is_open` is 0; the former values are kept beside the setting.
**Why**: v1's table may not change. Every list, search, ranking, sitemap and number already leaves out unlisted organizations, in v1 too, so most of FR-003 holds without a second rule.
**Rejected**: checking a new flag in every query. One forgotten query would leak.

## R2. Who may know

**Decision**: one function, `knowsOrganization`, gives nothing, the introduction or everything. `loadOrganization` and `organizationTx`, which all endpoints of an organization already use, answer 404 with the text for an unknown organization. Site staff are those of `auth.CanEditOrganization`.
**Exceptions**: withdrawing one's own request, and answering a waiting invitation, need no more than that request or invitation.
**Found besides**: the list of users names all organizations, unlisted ones too. Private ones are left out of it. Unlisted ones stay, since FR-014 changes nothing for them. That list is shared by all viewers, so members do not see the name there either.

## R3. Closing and opening again

**Decision**: closing sets `is_organization_private` and notes the item in the new table `organization_closed`. Turning the setting off opens what is noted. The note is also the record on which points and ratings from before rest, so it goes only when the item is public again. Once somebody changes the visibility or the organizations of an item, its note is marked `stays_private` and the setting does not open it any more.
**Own**: linked to this organization and to no other that is not dissolved, as in `service/organization/dissolve.go`. **Public**: `is_public` or `is_visible`, not private to an organization, and for contests not limited to named people. A contest that is only missing from the lists is public, as its link works.

## R4. Confirmation

**Decision**: the preview carries a digest of the ids it lists. The change sends it back. If the list is not empty and the digest differs, the answer is 409 with the new preview. The organization is locked meanwhile, and the check for running contests is made in the same transaction.
**Rejected**: a flag "confirmed", which would accept a list that nobody saw.

## R5. Which contests hold it up

Running ones, and coming ones with a registration of somebody who is not a member. People who are only invited count as well: they would lose the contest too. Virtual runs do not; people outside are taken out of the contest they are in, like when an organization is dissolved.

## R6. Points of outsiders

`scoring.CalculatePP` counts public problems only, so the next calculation would take away points for closed ones.
**Decision**: its one rule also counts submissions made before a problem was closed. Later ones do not count, as for any problem of an organization. The breakdown of points shows such a problem without code and name to those who may not see it. `applyDecay` treats a closed contest as public, so rebuilt ratings stay the same. The notes also keep an item from being erased with a dissolved organization: like a rated contest it stays, hidden, with everybody's submissions. Contribution points of authors follow the existing rule for problems that are not public and are recalculated both times.

## R7. Paused requests

**Decision**: a request stays as it is; the queries of badges and of the overview leave out organizations that are paused or private. Unread notifications "asks to join" of that organization are marked read when the pause begins, so the bell does not count them. Nothing is sent when it ends.
An invited person who asks to join still joins, as both sides said yes.

## R8. Staying private

`service/problem` and `service/contest` call `models.KeepVisibility` in the transaction that saves an item (in `models`, as `service/organization` already imports `service/problem`): if it became public and belongs, or belonged before the change, to a private organization alone, the change is refused with the code `organization_private`. Both the pages of organizations and those of site staff save through them.

## R9. Comments on posts

The list of comments shows those on posts of any organization to everybody. It gets the rule of the posts themselves: members and `judge.edit_all_post`.

## Limits

- Pages for guests are cached for 15 seconds, the list of users for 10. A name can be seen that long after the setting is turned on.
- If a private organization is renamed, somebody whose request waits sees the new name.
- The old site treats it as unlisted (see the spec).
