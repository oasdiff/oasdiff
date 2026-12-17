package adjust

import (
	"slices"

	"github.com/oasdiff/oasdiff/checker/rules"
)

// List holds the adjustments of one change, in the order they are applied in
// (see precedence) and, among equals, the order they were found in. A change
// is copied by value, so adding and removing return a new list and leave the
// receiver as it was.
type List []Adjustment

// With adds an adjustment, unless the list has it already: a change can
// gather the same fact from more than one place.
func (list List) With(adjustment Adjustment) List {
	if slices.Contains(list, adjustment) {
		return list
	}
	result := append(slices.Clone(list), adjustment)
	slices.SortStableFunc(result, func(a, b Adjustment) int {
		return int(a.precedence()) - int(b.precedence())
	})
	return result
}

func (list List) Without(adjustment Adjustment) List {
	var result List
	for _, a := range list {
		if a != adjustment {
			result = append(result, a)
		}
	}
	return result
}

// Apply applies the adjustments to the judgment of rule, one at a time. It
// returns the level they lead to, and the id of the comment of each
// adjustment that changed the level (or noted why it could not be applied) on
// the way.
func (list List) Apply(rule rules.Rule) (rules.Level, []string) {
	var comments []string
	j := judgmentOf(rule)
	level := j.level()
	for _, adjustment := range list {
		before := j
		j = adjustment.adjust(rule, j)
		adjusted := j.level()
		if adjusted != level {
			comments = append(comments, adjustment.commentId(rule))
		} else if n, ok := adjustment.(note); ok {
			if id := n.noteCommentId(rule, before); id != "" {
				comments = append(comments, id)
			}
		}
		level = adjusted
	}
	return level, comments
}
