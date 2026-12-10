package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// propertyAdjustments returns the facts about a property that alter how a
// change to it is judged: it is under an odd number of `not` keywords, where
// a change has the opposite effect, and it is readOnly or writeOnly, so it
// does not appear in requests or in responses. propertyDiff is nil for a
// property that was added or removed, which has no diff to read the last two
// from.
func propertyAdjustments(property schemawalk.Property, propertyDiff *diff.SchemaDiff) adjust.List {
	var result adjust.List
	if property.Negated {
		result = result.With(adjust.Negation{})
	}
	if propertyDiff != nil {
		if propertyDiff.Revision.ReadOnly {
			result = result.With(adjust.Guard(GuardReadOnly))
		}
		if propertyDiff.Revision.WriteOnly {
			result = result.With(adjust.Guard(GuardWriteOnly))
		}
	}
	return result
}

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
