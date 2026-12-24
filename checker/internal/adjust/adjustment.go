package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// Adjustment is how one fact about the place a change was found at alters
// the judgment of its rule. The implementations are the ones in this package.
type Adjustment interface {
	// adjust returns the judgment as the fact alters it.
	adjust(rule rules.Rule, j judgment) judgment
	// commentId names the comment that explains the level of a change of
	// rule, for an adjustment that changed it.
	commentId(rule rules.Rule) string
	// precedence places the adjustment among the others of one change.
	precedence() precedence
}
