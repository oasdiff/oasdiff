package checker

import "slices"

// levelAdjustments are the adjustments of one change. A change is copied by
// value, so adding and removing return a new list and leave the receiver as
// it was.
type levelAdjustments []levelAdjustment

// with adds an adjustment, unless the list has it already: a change can
// gather the same fact from more than one place.
func (adjustments levelAdjustments) with(adjustment levelAdjustment) levelAdjustments {
	if slices.Contains(adjustments, adjustment) {
		return adjustments
	}
	return append(slices.Clone(adjustments), adjustment)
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

// inOrder returns the adjustments in the order they are applied in (see
// adjustmentPrecedence), keeping the order found in among equals.
func (adjustments levelAdjustments) inOrder() levelAdjustments {
	ordered := slices.Clone(adjustments)
	slices.SortStableFunc(ordered, func(a, b levelAdjustment) int {
		return int(a.precedence()) - int(b.precedence())
	})
	return ordered
}
