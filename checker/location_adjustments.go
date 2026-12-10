package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
)

// additionalPropertiesFalse returns the adjustment for a property that was
// removed from a request object, or added to a response object, if an object
// with additionalProperties: false rejects it there (see
// object.RejectedAsAdditional). direction is the side the check is on.
func additionalPropertiesFalse(direction Direction, property schemawalk.Property) adjust.List {
	if object.RejectedAsAdditional(direction, property) {
		return adjust.List{adjust.AdditionalPropertiesFalse{}}
	}
	return nil
}

// removal returns the adjustment for a property or a parameter that was
// removed from a request, with whether the base required it.
func removal(required bool) adjust.List {
	return adjust.List{adjust.Removal{Required: required}}
}
