// Package fingerprint computes the identifier that a change and a finding are
// matched by across runs.
package fingerprint

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
)

// Length is the number of characters in a fingerprint.
const Length = 12

// Of returns a short identifier for the change or finding with the given rule
// id, operation, path and message arguments. It is the same for the same
// four values, so a tool can match an item across versions of a spec, and
// the changelog and validate commands share it so that a tool can match the
// items of either.
func Of(id, operation, path string, args []any) string {
	h := fmt.Sprintf("%s:%s:%s:%s", id, operation, path, serializeArgs(args))
	sum := sha256.Sum256([]byte(h))
	return hex.EncodeToString(sum[:])[:Length]
}

// serializeArgs joins the args into a deterministic string: the %v verb
// prints the keys of a map in sorted order.
func serializeArgs(args []any) string {
	if len(args) == 0 {
		return ""
	}
	parts := make([]string, len(args))
	for i, a := range args {
		parts[i] = fmt.Sprintf("%v", a)
	}
	return strings.Join(parts, ";")
}
