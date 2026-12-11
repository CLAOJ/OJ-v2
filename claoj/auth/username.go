package auth

import (
	"regexp"
	"strconv"
)

// DeletedUsernamePrefix starts the anonymized username of a deactivated account
// (see api/v2/auth.DeleteAccount).
const DeletedUsernamePrefix = "deleted_"

// reservedUsernamePattern matches the usernames self-service deletion writes:
// "deleted_" followed by the auth_user id. Case-insensitive because MySQL's
// default collation makes "Deleted_5" and "deleted_5" the same username.
var reservedUsernamePattern = regexp.MustCompile(`(?i)^` + DeletedUsernamePrefix + `[0-9]+$`)

// DeletedUsername is the anonymized username a deactivated account gets. It
// must not be taken by a live account: a collision makes the deletion fail.
func DeletedUsername(userID uint) string {
	return DeletedUsernamePrefix + strconv.FormatUint(uint64(userID), 10)
}

// IsReservedUsername reports whether username belongs to the namespace used for
// deactivated accounts. Every path that lets a username be chosen (register,
// admin create, admin rename, OAuth name generation) must refuse it.
func IsReservedUsername(username string) bool {
	return reservedUsernamePattern.MatchString(username)
}
