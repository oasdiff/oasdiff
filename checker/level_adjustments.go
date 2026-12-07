package checker

import "slices"

// levelAdjustments are the adjustments of one change, kept in the order they
// are applied in (see adjustmentPrecedence) and, among equals, the order they
// were found in. A change is copied by value, so adding and removing return a
// new list and leave the receiver as it was.
type levelAdjustments []levelAdjustment

// with adds an adjustment, unless the list has it already: a change can
// gather the same fact from more than one place.
func (adjustments levelAdjustments) with(adjustment levelAdjustment) levelAdjustments {
	if slices.Contains(adjustments, adjustment) {
		return adjustments
	}
	result := append(slices.Clone(adjustments), adjustment)
	slices.SortStableFunc(result, func(a, b levelAdjustment) int {
		return int(a.precedence()) - int(b.precedence())
	})
	return result
}

func (adjustments levelAdjustments) without(adjustment levelAdjustment) levelAdjustments {
	var result levelAdjustments
	for _, a := range adjustments {
		if a != adjustment {
			result = append(result, a)
		}
	}
	return result
}
