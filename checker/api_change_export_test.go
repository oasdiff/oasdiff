package checker

// WithoutSchemaDiffs clears the fields that point into the diff. A test in
// checker_test cannot set them on its expected value, so it clears them on the
// actual one before comparing.
func (c ApiChange) WithoutSchemaDiffs() ApiChange {
	c.schema, c.root, c.propertyPath = nil, nil, ""
	return c
}

// WithoutAdjustments clears the facts the walk recorded about the place the
// change was found at, for the same reason. What they did to the change is in
// its level and its comment.
func (c ApiChange) WithoutAdjustments() ApiChange {
	c.adjustments = nil
	return c
}
