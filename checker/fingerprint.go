package checker

import "github.com/oasdiff/oasdiff/internal/fingerprint"

// Fingerprint returns the identifier that c is matched by across versions of
// a spec: the fingerprint of its id, operation, path, and args.
func Fingerprint(c Change) string {
	return fingerprint.Of(c.GetId(), c.GetOperation(), c.GetPath(), c.GetArgs())
}
