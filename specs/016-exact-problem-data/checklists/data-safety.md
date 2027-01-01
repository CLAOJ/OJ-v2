# Data Safety and Setter Experience Checklist: Problem Numbers and Tests Are Kept Exactly

**Purpose**: Check that the requirements about not losing or silently changing data, and about messages to setters and solvers, are complete and clear
**Created**: 2027-01-01
**Feature**: [spec.md](../spec.md)

**Note**: This list belongs to the reviewer. `[x]` means the reviewer finds the requirement well written, not that it is built.

## Requirement Completeness

- [ ] CHK001 Is every way to create or edit a problem that the limits apply to named? [Completeness, Spec §FR-004]
- [ ] CHK002 Is it stated which settings survive when the last test is deleted? [Completeness, Spec §FR-008]
- [ ] CHK003 Are the contents of the out-of-step notice (what it means, the reason, what to do) specified? [Completeness, Spec §FR-013, US2-6]
- [ ] CHK004 Is it specified what a solver is told when a submission is refused? [Completeness, Spec §FR-009]

## Requirement Clarity

- [ ] CHK005 Is "changed" defined against one unambiguous earlier value? [Clarity, Spec §FR-001]
- [ ] CHK006 Are the bounds of each limit, and the treatment of values finer than a millisecond, exact? [Clarity, Spec §FR-004, Assumptions]
- [ ] CHK007 Is "out of step" defined so that two readers would judge a problem the same way? [Clarity, Spec §Terms]
- [ ] CHK008 Is "managed by hand" defined well enough to tell which problems are excepted? [Clarity, Spec §Terms, §FR-010]

## Requirement Consistency

- [ ] CHK009 Do the rules for stored values outside the limits agree between saving, copying and importing? [Consistency, Spec §FR-005, Edge Cases]
- [ ] CHK010 Is refusing submissions without tests consistent with accepting them when the site cannot tell? [Consistency, Spec §FR-009, Edge Cases]

## Scenario and Edge Case Coverage

- [ ] CHK011 Are requirements defined for two setters saving different fields, and the same field? [Coverage, Spec §US1-2, Edge Cases]
- [ ] CHK012 Is a failed deletion of the last test covered, including how to recover? [Coverage, Spec §FR-014, Edge Cases]
- [ ] CHK013 Are problems from the old site, which have tests only as judge files, protected from being emptied? [Coverage, Spec §Edge Cases]
- [ ] CHK014 Are lists of tests that were broken before the release covered? [Coverage, Spec §US2-8]
- [ ] CHK015 Is what happens to needed subtasks specified for every position of the deleted one? [Coverage, Spec §FR-012]

## Measurability and Non-Functional Requirements

- [ ] CHK016 Can SC-002 be judged for any state of the tests without knowing the implementation? [Measurability, Spec §SC-002]
- [ ] CHK017 Are language, phone, theme, keyboard and screen reader requirements stated for every new message? [Coverage, Spec §FR-006, §FR-015]

## Notes

- `/speckit-implement` reads the state of this list but does not change its marks.
