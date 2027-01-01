# Guidance and Data Safety Checklist: Problem Forms That Explain Themselves

**Purpose**: Check that the requirements about messages, codes, limits and test data are complete and clear
**Created**: 2027-01-02
**Feature**: [spec.md](../spec.md)

**Note**: This list belongs to the reviewer. `[x]` means the reviewer finds the requirement well written, not that it is built.

- [ ] CHK001 Is every refusal that must stand at a field named? [Completeness, Spec §FR-003]
- [ ] CHK002 Is it specified where a refusal without a field appears? [Coverage, Spec §US1-4]
- [ ] CHK003 Is the code rule stated in one place and referred to by every way of creating? [Consistency, Spec §Terms, §FR-005]
- [ ] CHK004 Is the suggestion exact enough to predict the code of any name? [Clarity, Spec §FR-006]
- [ ] CHK005 Is the exception for C++ unambiguous about what is still shown? [Clarity, Spec §FR-008]
- [ ] CHK006 Is behavior defined when own limits cannot be loaded? [Exception Flow, Spec §FR-009]
- [ ] CHK007 Is it defined which tests may move where? [Clarity, Spec §FR-013, Edge Cases]
- [ ] CHK008 Are conflicts with other setters while reordering covered? [Coverage, Spec §US4-7]
- [ ] CHK009 Is it clear that needed subtasks mean the same subtasks, not the same numbers? [Clarity, Spec §FR-014]
- [ ] CHK010 Are the states of a problem without text and PDF covered until the PDF is there? [Coverage, Spec §FR-015, §FR-016]
- [ ] CHK011 Are keyboard, screen reader and phone requirements stated for every new control? [Coverage, Spec §FR-001, §FR-013, §FR-017]

## Notes

- `/speckit-implement` reads the state of this list but does not change its marks.
