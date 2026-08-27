package alarmquery

import "errors"

var (
	// ErrNotFound indicates that the alarm UUID does not exist.
	ErrNotFound = errors.New("alarm not found")
	// ErrInvalidParameter indicates a query or processing value rejected by Logic.
	ErrInvalidParameter = errors.New("invalid alarm parameter")
)
