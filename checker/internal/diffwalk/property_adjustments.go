package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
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
