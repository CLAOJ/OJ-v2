# Data Model

No table, column or stored value changes.

| Shown | Read from | Condition |
|---|---|---|
| Waiting invitation | `organization_invitation` | of the viewer, `waiting`, not past `expires_at`, organization not dissolved |
| Open organization request | `suggestion`, kinds `organization` and `org_problems` | of the viewer, `waiting`, `accepting` (shown as waiting) or `changes`; also a closed one with an unseen answer |
| Earlier organization request | the same | all others |
| Request to join | `judge_organizationrequest` | of the viewer, state `P`, organization not dissolved, viewer not a member. Whether it is ignored is neither read nor sent |
| Numbers of the lists | `judge_organizationrequest`, `organization_ignored` | same conditions as the lists |
