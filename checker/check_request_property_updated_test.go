package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// adding a new required request property
func TestRequiredRequestPropertyAdded(t *testing.T) {
	s1, err := open("../data/checker/request_property_added_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_added_revision.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyUpdatedCheck), d, osm, checker.INFO)
	requireSingleApiChange(t, checker.ApiChange{
		Id:          checker.NewRequiredRequestPropertyId,
		Args:        []any{"description"},
		Operation:   "POST",
		Path:        "/products",
		OperationId: "addProduct",
	}, errs)
}

// adding two new request properties, one required, one optional
func TestRequiredRequestPropertiesAdded(t *testing.T) {
	s1, err := open("../data/checker/request_property_added_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_added_revision2.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyUpdatedCheck), d, osm, checker.INFO)
	requireApiChanges(t, []checker.ApiChange{
		{
			Id:          checker.NewRequiredRequestPropertyId,
			Args:        []any{"description"},
			Operation:   "POST",
			Path:        "/products",
			OperationId: "addProduct",
		},
		{
			Id:          checker.NewOptionalRequestPropertyId,
			Args:        []any{"info"},
			Operation:   "POST",
			Path:        "/products",
			OperationId: "addProduct",
		}}, errs)
}

// adding a new required request property with source tracking
func TestRequiredRequestPropertyAdded_WithSources(t *testing.T) {
	loader := newLoaderWithOriginTracking()
	s1, err := open("../data/checker/request_property_added_base.yaml", loader)
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_added_revision.yaml", loader)
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyUpdatedCheck), d, osm, checker.INFO)
	requireSingleChange(t, errs, checker.NewRequiredRequestPropertyId)

	// Added property: base source is nil (property doesn't exist in base), revision source points to the property
	require.Empty(t, errs[0].GetBaseSource())
	require.NotEmpty(t, errs[0].GetRevisionSource())
	require.Equal(t, "../data/checker/request_property_added_revision.yaml", errs[0].GetRevisionSource().File)
	require.NotZero(t, errs[0].GetRevisionSource().Line)
}

// adding a new optional request property
func TestRequiredOptionalPropertyAdded(t *testing.T) {
	s1, err := open("../data/checker/request_property_added_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_added_revision.yaml")
	require.NoError(t, err)

	s2.Spec.Paths.Value("/products").Post.RequestBody.Value.Content["application/json"].Schema.Value.Required = []string{"name"}
	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyUpdatedCheck), d, osm, checker.INFO)
	requireSingleApiChange(t, checker.ApiChange{
		Id:          checker.NewOptionalRequestPropertyId,
		Args:        []any{"description"},
		Operation:   "POST",
		Path:        "/products",
		OperationId: "addProduct",
	}, errs)
}

// removing a required request property
func TestRequiredRequestPropertyRemoved(t *testing.T) {
	s1, err := open("../data/checker/request_property_added_revision.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_added_base.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyUpdatedCheck), d, osm, checker.INFO)
	requireSingleApiChange(t, checker.ApiChange{
		Id:          checker.RequestPropertyRemovedId,
		Args:        []any{"description"},
		Operation:   "POST",
		Path:        "/products",
		OperationId: "addProduct",
	}, errs)
}

// adding a new required request property with a default value
func TestRequiredRequestPropertyAddedWithDefault(t *testing.T) {
	s1, err := open("../data/checker/request_property_added_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_added_with_default.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyUpdatedCheck), d, osm, checker.INFO)
	requireSingleApiChange(t, checker.ApiChange{
		Id:          checker.NewRequiredRequestPropertyWithDefaultId,
		Args:        []any{"description"},
		Comment:     checker.RequiredRequestPropertyWithDefaultCommentId,
		Operation:   "POST",
		Path:        "/products",
		OperationId: "addProduct",
	}, errs)
}

// wrapping a concrete request body object into a oneOf of object
// alternatives is a breaking restructuring (#702): under oneOf a previously
// valid payload can match multiple overlapping alternatives and be rejected.
// The moved properties must not be reported as removed, and the wrapping must
// be reported once as request-body-wrapped-in-one-of (ERR), not as
// request-property-became-optional. Reproduces oasdiff/oasdiff#702.
//
// Runs the full check set so it also asserts the mechanical artifacts
// (one-of-added, type-generalized) are suppressed. The fixture moves both
// required (foo, bar) and optional (baz) properties into the wrapping, so the
// moved-property suppression is exercised for both.
func TestRequestPropertyOneOfWrappingIsBreaking(t *testing.T) {
	s1, err := open("../data/checker/request_property_one_of_wrapped_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_one_of_wrapped_revision.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)

	require.False(t, containsId(errs, checker.RequestPropertyRemovedId),
		"properties moved into a oneOf wrapping must not be reported as removed (#702)")
	require.False(t, containsId(errs, checker.RequestPropertyBecameOptionalId),
		"oneOf wrapping must not be reported as became-optional (#702)")

	// The mechanical artifacts of the wrapping (the added oneOf alternatives,
	// the top-level type going to "any") are redundant with the single wrapped
	// finding and must be suppressed too.
	require.False(t, containsId(errs, checker.RequestBodyOneOfAddedId),
		"the wrapping's added alternatives must not also be reported as one-of-added (#702)")
	require.False(t, containsId(errs, checker.RequestBodyTypeGeneralizedId),
		"the wrapping's top-level type change to 'any' must not also be reported (#702)")

	// The wrapping must be reported exactly once per request body (not per
	// property), as a breaking error, and nothing else.
	require.Len(t, errs, 1, "a oneOf wrapping must produce exactly one finding (#702)")
	change := requireChange(t, errs, checker.RequestBodyWrappedInOneOfId)
	require.Equal(t, checker.ERR, change.GetLevel())
}

// wrapping a request body in a oneOf that keeps the original schema as one of
// the alternatives is a warning, not an error: every payload the base accepted
// still matches that alternative, but oneOf rejects one matching a second
// alternative too, and the spec does not say whether the alternatives overlap
func TestRequestPropertyOneOfWrappedOriginalPreserved(t *testing.T) {
	s1, err := open("../data/checker/request_property_one_of_wrapped_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_one_of_wrapped_original_preserved_revision.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)

	require.Len(t, errs, 1)
	change := requireChange(t, errs, checker.RequestBodyWrappedInOneOfOriginalPreservedId)
	require.Equal(t, checker.WARN, change.GetLevel())
	require.NotEmpty(t, change.GetComment(checker.NewDefaultLocalizer()))
}

// A property added or deleted inside an unflattened allOf branch is as
// doubtful as a modified one: another branch may already describe it. All
// three now carry the all-of-not-flattened disclaimer and
// cap to warning, where previously only the modified property did (#1152).
func TestRequestProperty_AllOfBranchExistenceCarriesDisclaimer(t *testing.T) {
	s1, err := open("../data/checker/allof_property_existence_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/allof_property_existence_revision.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	changes := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)

	localizer := checker.NewDefaultLocalizer()
	for _, id := range []string{
		checker.NewRequiredRequestPropertyId,
		checker.RequestPropertyRemovedId,
		checker.RequestPropertyTypeChangedId,
	} {
		change := requireChange(t, changes, id)
		require.Equal(t, checker.WARN, change.GetLevel(), id)
		require.Contains(t, change.GetComment(localizer), "`allOf` branches one at a time", id)
	}
}

// A keyword change beside an unchanged allOf is as doubtful as one inside a
// changed branch: the node's effective schema is still the unflattened
// merge, so an unchanged branch may already guarantee what the keyword
// seems to narrow. The disclaimer keys on the allOf's presence in the
// schemas, not on the allOf having changed.
func TestRequestProperty_UnchangedAllOfSiblingCarriesDisclaimer(t *testing.T) {
	s1, err := open("../data/checker/allof_unchanged_sibling_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/allof_unchanged_sibling_revision.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	changes := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)

	change := requireChange(t, changes, checker.RequestPropertyMaxLengthDecreasedId)
	require.Equal(t, checker.WARN, change.GetLevel())
	require.Contains(t, change.GetComment(checker.NewDefaultLocalizer()), "`allOf` branches one at a time")
}

// A property removed from a request object that has additionalProperties:
// false is an error: a request that still sends it is rejected. On an open
// object it stays the warning, as it does for a name that patternProperties
// still admits. A readOnly property was never sent.
func TestRequestPropertyRemoved_AdditionalPropertiesFalse(t *testing.T) {
	s1, err := open("../data/checker/request_property_removed_closed_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_removed_closed_revision.yaml")
	require.NoError(t, err)
	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	changes := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyUpdatedCheck), d, osm, checker.INFO)

	ids, levels := map[string]string{}, map[string]checker.Level{}
	for _, change := range changes {
		name := change.(checker.ApiChange).Args[0].(string)
		ids[name], levels[name] = change.GetId(), change.GetLevel()
	}

	require.Equal(t, map[string]string{
		"gone":      checker.RequestPropertyRemovedWithAdditionalPropertiesFalseId,
		"x-trace":   checker.RequestPropertyRemovedId,
		"open/gone": checker.RequestPropertyRemovedId,
	}, ids)
	require.Equal(t, map[string]checker.Level{"gone": checker.ERR, "x-trace": checker.WARN, "open/gone": checker.WARN}, levels)
	require.Equal(t, "removed the request property `gone` from an object that has `additionalProperties: false`",
		findChangeByText(t, changes, checker.RequestPropertyRemovedWithAdditionalPropertiesFalseId, "`gone`").GetUncolorizedText(checker.NewDefaultLocalizer()))
}
