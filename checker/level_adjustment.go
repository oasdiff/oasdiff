package checker

// levelAdjustment is how one fact about the place a change was found at
// alters the judgment of its rule: the operation is a webhook, the schema is
// under `not`, the property is readOnly. The code that finds the fact adds
// the adjustment to the change, and ApiChange.adjustLevel applies them.
type levelAdjustment interface {
	// adjust returns the judgment as the fact alters it.
	adjust(rule BackwardCompatibilityRule, j judgment) judgment
	// commentId names the comment that explains the change's level, for an
	// adjustment that changed it.
	commentId() string
	// precedence places the adjustment among the others of one change.
	precedence() adjustmentPrecedence
}
