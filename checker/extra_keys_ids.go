package checker

// extraKeysIds are the ids that a body, or a property, reports a change of an
// extraKeysKeyword with.
type extraKeysIds struct {
	narrowed, widened string
	// added and removed are for a keyword whose subschema has ids of its own.
	added, removed string
}
