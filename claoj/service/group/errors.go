// Package group provides Django-group (role) management services.
package group

import "errors"

// Service errors
var (
	ErrGroupNotFound       = errors.New("group: group not found")
	ErrGroupNameExists     = errors.New("group: group name already exists")
	ErrEmptyGroupName      = errors.New("group: group name cannot be empty")
	ErrGroupNameTooLong    = errors.New("group: group name is too long")
	ErrUserNotFound        = errors.New("group: user not found")
	ErrUnknownPermissionID = errors.New("group: one or more permission IDs do not exist")
	ErrUnknownGroupID      = errors.New("group: one or more group IDs do not exist")
	ErrUnknownStyle        = errors.New("group: the style does not exist or cannot belong to a group")
	ErrStyleNotAllowed     = errors.New("group: this person may not have the style")
	ErrStyleLocked         = errors.New("group: a restriction sets the style of this person")
	// ErrChanged: somebody else changed the group or person since it was read.
	ErrChanged = errors.New("group: changed by somebody else")
)
