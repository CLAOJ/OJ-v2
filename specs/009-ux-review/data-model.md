# Data Model

No table changes. New type of `notification`: key `organization_join_request`, parameters `organization` and `username`, link to the management page.

Kept in the browser tab (`sessionStorage`): `problemTrail` = `{ href, name?, items: [{ code, name, solved }] }`, at most one page of a list or one exam.
