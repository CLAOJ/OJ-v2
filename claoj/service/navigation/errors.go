// Package navigation provides navigation bar management services.
package navigation

import "errors"

// Service errors
var (
	ErrNavNotFound        = errors.New("navigation: entry not found")
	ErrInvalidNavID       = errors.New("navigation: invalid navigation ID")
	ErrEmptyKey           = errors.New("navigation: key cannot be empty")
	ErrEmptyLabel         = errors.New("navigation: label cannot be empty")
	ErrEmptyPath          = errors.New("navigation: path cannot be empty")
	ErrKeyExists          = errors.New("navigation: key already exists")
	ErrInvalidRegex       = errors.New("navigation: invalid regex")
	ErrParentNotFound     = errors.New("navigation: parent not found")
	ErrOrderChanged       = errors.New("navigation: the entries changed")
	ErrInvalidTranslation = errors.New("navigation: invalid translation")
	ErrParentCycle        = errors.New("navigation: parent would create a cycle")
)
