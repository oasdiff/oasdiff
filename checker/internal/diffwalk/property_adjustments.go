package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// PropertyAdjustments returns the facts about a property that alter how a
// change to it is judged: it is under an odd number of `not` keywords, where
// a change has the opposite effect, and it is readOnly or writeOnly, so it
// does not appear in requests or in responses. propertyDiff is nil for a
// property that was added or removed, which has no diff to read the last two
// from.
func PropertyAdjustments(property schemawalk.Property, propertyDiff *diff.SchemaDiff) adjust.List {
	var result adjust.List
	if property.Negated {
		result = result.With(adjust.Negation{})
	}
	if propertyDiff != nil {
		if propertyDiff.Revision.ReadOnly {
			result = result.With(adjust.Guard(rules.GuardReadOnly))
		}
		if propertyDiff.Revision.WriteOnly {
			result = result.With(adjust.Guard(rules.GuardWriteOnly))
		}
	}
	return result
}

// addedOrRemovedAdjustments returns the facts about a property that was added
// or removed, on the given side of the wire, that alter how the change is
// judged. Beside those of PropertyAdjustments:
//
//   - a property removed from a request is a removal, with whether the base
//     required it;
//   - a property removed from a request object, or added to a response object,
//     that an object with additionalProperties: false or
//     unevaluatedProperties: false rejects there (see
//     object.RejectedAsAdditional).
func addedOrRemovedAdjustments(direction rules.Direction, referrers func() schemawalk.Referrers, property schemawalk.Property, removed bool) adjust.List {
	result := PropertyAdjustments(property, nil)
	if removed && direction == rules.DirectionRequest {
		result = result.With(adjust.Removal{Required: object.RequiredInBase(referrers(), property)})
	}
	if removed == (direction == rules.DirectionRequest) {
		switch object.RejectedAsAdditional(direction, referrers, property) {
		case object.RejectedByAdditionalProperties:
			result = result.With(adjust.AdditionalPropertiesFalse{})
		case object.RejectedByUnevaluatedProperties:
			result = result.With(adjust.UnevaluatedPropertiesFalse{})
		}
	}
	return result
}

// addedEnumValueAdjustments returns the facts about a value added to the enum
// of a property that alter how the change is judged: another anyOf branch of
// the base already accepted the value.
func addedEnumValueAdjustments(property schemawalk.Property, propertyDiff *diff.SchemaDiff, value any, referrers func() schemawalk.Referrers) adjust.List {
	if values.OpenUnionAccepted(property, propertyDiff, value, referrers) {
		return adjust.List{adjust.OpenUnion{}}
	}
	return nil
}

// removedEnumValueAdjustments is addedEnumValueAdjustments for a value
// removed from the enum: another anyOf branch of the revision still accepts
// it.
func removedEnumValueAdjustments(property schemawalk.Property, propertyDiff *diff.SchemaDiff, value any, referrers func() schemawalk.Referrers) adjust.List {
	if values.OpenUnionStillAccepts(property, propertyDiff, value, referrers) {
		return adjust.List{adjust.OpenUnion{}}
	}
	return nil
}
