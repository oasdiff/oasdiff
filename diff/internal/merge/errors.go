package merge

import (
	"errors"
	"fmt"
)

// ErrPathItemNil reports a path or a webhook with no path item.
var ErrPathItemNil = errors.New("path item is nil")

// DuplicateEndpointError reports two operations that are the same endpoint
// and have the same x-since-date, so neither can be chosen.
type DuplicateEndpointError struct {
	Method  string
	Path1   string // the path, or the name of the webhook
	Source1 string
	Path2   string
	Source2 string
	Webhook bool
}

func (e *DuplicateEndpointError) Error() string {
	return fmt.Sprintf("duplicate endpoint: %s %s in %s and %s %s in %s", e.Method, e.Path1, e.Source1, e.Method, e.Path2, e.Source2)
}

// InvalidSinceDateError reports an x-since-date that is not a date.
type InvalidSinceDateError struct {
	Source  string
	Method  string
	Path    string // the path, or the name of the webhook
	Webhook bool
	Err     error
}

func (e *InvalidSinceDateError) Error() string {
	return fmt.Sprintf("invalid %s extension value in %s (%s %s), %s", SinceDateExtension, e.Source, e.Method, e.Path, e.Err)
}

func (e *InvalidSinceDateError) Unwrap() error {
	return e.Err
}
