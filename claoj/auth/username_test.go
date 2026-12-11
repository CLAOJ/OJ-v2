package auth

import "testing"

func TestIsReservedUsername(t *testing.T) {
	reserved := []string{"deleted_0", "deleted_5", "deleted_1234", "Deleted_5", "DELETED_12"}
	for _, name := range reserved {
		if !IsReservedUsername(name) {
			t.Errorf("%q should be reserved", name)
		}
	}

	// Everything else stays available: the rule is "deleted_" + digits, nothing
	// more (usernames that merely contain "deleted" are fine).
	free := []string{"", "deleted", "deleted_", "deleted_x", "deleted_5x",
		"xdeleted_5", "undelated_5", "deleted5", "del_eted_5", "Deleted_5_"}
	for _, name := range free {
		if IsReservedUsername(name) {
			t.Errorf("%q should not be reserved", name)
		}
	}
}

// The name the deletion path writes is by definition reserved, and it is built
// from the id so a second deletion of the same row cannot collide.
func TestDeletedUsernameIsReserved(t *testing.T) {
	if got := DeletedUsername(42); got != "deleted_42" {
		t.Fatalf("DeletedUsername(42) = %q", got)
	}
	if !IsReservedUsername(DeletedUsername(0)) || !IsReservedUsername(DeletedUsername(4294967295)) {
		t.Fatal("the generated deleted username is not reserved")
	}
}
