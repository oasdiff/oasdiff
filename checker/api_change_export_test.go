package checker

import "github.com/oasdiff/oasdiff/checker/internal/adjust"

// WithoutSchemaDiffs clears the fields that point into the diff. A test in
// checker_test cannot set them on its expected value, so it clears them on the
// actual one before comparing.
func (c ApiChange) WithoutSchemaDiffs() ApiChange {
	c.schema, c.root, c.propertyPath = nil, nil, ""
	return c
}

// WithoutRule clears the rule of the change. A test in checker_test cannot set
// it on its expected value, so it clears it on the actual one before
// comparing.
func (c ApiChange) WithoutRule() ApiChange {
	c.rule = nil
	return c
}

// WithGuard adds a guard to an expected change, the way the walk records one
// for a readOnly or writeOnly property. A test in checker_test cannot set it
// in a literal.
func (c ApiChange) WithGuard(guard Guard) ApiChange {
	return c.withAdjustments(adjust.List{adjust.Guard(guard)})
}

// WithRemoval records on an expected change that the element it removes from
// a request was required in the base, or optional.
func (c ApiChange) WithRemoval(required bool) ApiChange {
	return c.withAdjustments(removal(required))
}
