// Package bound says how the value of a numeric keyword changed: whether it
// went up or down, whether a bound was set or removed, and whether one value
// of multipleOf is an integer multiple of another.
package bound

import "github.com/oasdiff/oasdiff/diff"

// Increased reports whether the value went up. It compares two values of the
// same kind, uint64 or float64, and is false for anything else.
func Increased(d *diff.ValueDiff) bool {
	return less(d.From, d.To)
}

// Decreased reports whether the value went down (see Increased).
func Decreased(d *diff.ValueDiff) bool {
	return less(d.To, d.From)
}

func less(a, b any) bool {
	if aUint64, ok := a.(uint64); ok {
		bUint64, ok := b.(uint64)
		return ok && aUint64 < bUint64
	}
	if aFloat64, ok := a.(float64); ok {
		bFloat64, ok := b.(float64)
		return ok && aFloat64 < bFloat64
	}
	return false
}

// UintSet reports whether a bound such as minItems was set. Its zero is the
// absent constraint: minItems: 0 requires nothing, so the diff reports absence
// as 0 rather than nil, and setting the bound is a change from zero.
func UintSet(d *diff.ValueDiff) bool {
	return d != nil && d.From == uint64(0) && d.To != uint64(0)
}

// UintUnset reports whether such a bound was removed: a change to zero (see
// UintSet).
func UintUnset(d *diff.ValueDiff) bool {
	return d != nil && d.From != uint64(0) && d.To == uint64(0)
}
