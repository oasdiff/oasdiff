package checker

// extraKeysIds are the ids that one side of the wire reports a change of an
// extraKeysKeyword with.
type extraKeysIds struct {
	bodyNarrowed, bodyWidened         string
	propertyNarrowed, propertyWidened string
}
