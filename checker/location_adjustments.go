package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
)

// removal returns the adjustment for a property or a parameter that was
// removed from a request, with whether the base required it.
func removal(required bool) adjust.List {
	return adjust.List{adjust.Removal{Required: required}}
}
