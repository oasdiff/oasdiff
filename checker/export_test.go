package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/model"
)

// WithoutSchemaDiffs clears the fields that point into the diff. A test in
// checker_test cannot set them on its expected value, so it clears them on the
// actual one before comparing.
func WithoutSchemaDiffs(c ApiChange) ApiChange {
	return c.WithSchema(nil, nil, "")
}

// WithoutRule clears the rule of the change, which a test in checker_test
// cannot set on its expected value either.
func WithoutRule(c ApiChange) ApiChange {
	return model.WithoutRule(c)
}

// Guarded is the adjustment the walk records for a readOnly or writeOnly
// property, for an expected change. A test in checker_test cannot set it in a
// literal.
func Guarded(guard Guard) adjust.List {
	return adjust.List{adjust.Guard(guard)}
}

// Removal is the adjustment of an expected change that removes an element
// from a request: the element was required in the base, or optional.
func Removal(required bool) adjust.List {
	return adjust.List{adjust.Removal{Required: required}}
}
