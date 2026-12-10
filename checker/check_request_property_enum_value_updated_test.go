package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

// removing request property enum values
func TestRequestPropertyEnumValueRemovedCheck(t *testing.T) {
	s1, err := open("../data/checker/request_property_enum_value_updated_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_enum_value_updated_base.yaml")
	require.NoError(t, err)

	s2.Spec.Paths.Value("/pets").Post.RequestBody.Value.Content["application/json"].Schema.Value.Properties["category"].Value.Enum = []any{"dog", "cat"}

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyEnumValueUpdatedCheck), d, osm, checker.ERR)
	require.Len(t, errs, 1)

	requireApiChange(t, checker.ApiChange{
		Id:          checker.RequestPropertyEnumValueRemovedId,
		Args:        []any{"bird", "category"},
		Operation:   "POST",
		OperationId: "updatePet",
		Path:        "/pets",
	}, errs[0])
	require.Equal(t, "removed the enum value `bird` of the request property `category`", errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()))
}

// removing request read-only property enum values
func TestRequestReadOnlyPropertyEnumValueRemovedCheck(t *testing.T) {
	s1, err := open("../data/checker/request_property_enum_value_updated_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_enum_value_updated_base.yaml")
	require.NoError(t, err)

	s2.Spec.Paths.Value("/pets").Post.RequestBody.Value.Content["application/json"].Schema.Value.Properties["category"].Value.Enum = []any{"dog", "cat"}
	s2.Spec.Paths.Value("/pets").Post.RequestBody.Value.Content["application/json"].Schema.Value.Properties["category"].Value.ReadOnly = true

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyEnumValueUpdatedCheck), d, osm, checker.INFO)
	require.Len(t, errs, 1)

	requireApiChange(t, checker.ApiChange{
		Id:          checker.RequestReadOnlyPropertyEnumValueRemovedId,
		Args:        []any{"bird", "category"},
		Operation:   "POST",
		OperationId: "updatePet",
		Path:        "/pets",
	}.WithAdjustments(checker.Guarded(checker.GuardReadOnly)), errs[0])
	require.Equal(t, "removed the enum value `bird` of the request read-only property `category`", errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()))
}

// adding request property enum values
func TestRequestPropertyEnumValueAddedCheck(t *testing.T) {
	s1, err := open("../data/checker/request_property_enum_value_updated_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/request_property_enum_value_updated_base.yaml")
	require.NoError(t, err)

	s1.Spec.Paths.Value("/pets").Post.RequestBody.Value.Content["application/json"].Schema.Value.Properties["category"].Value.Enum = []any{"dog", "cat"}

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyEnumValueUpdatedCheck), d, osm, checker.INFO)
	require.Len(t, errs, 1)

	requireApiChange(t, checker.ApiChange{
		Id:          checker.RequestPropertyEnumValueAddedId,
		Args:        []any{"bird", "category"},
		Operation:   "POST",
		OperationId: "updatePet",
		Path:        "/pets",
	}, errs[0])
	require.Equal(t, "added the new `bird` enum value to the request property `category`", errs[0].GetUncolorizedText(checker.NewDefaultLocalizer()))
}

// adding or removing an enum value that a sibling anyOf branch accepts
func TestRequestPropertyEnumValueUpdatedOpenUnion(t *testing.T) {
	base, err := open("../data/checker/request_property_enum_open_union_base.yaml")
	require.NoError(t, err)
	revision, err := open("../data/checker/request_property_enum_open_union_revision.yaml")
	require.NoError(t, err)

	properties := func(s1, s2 *load.SpecInfo, id string) []any {
		d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
		require.NoError(t, err)
		errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyEnumValueUpdatedCheck), d, osm, checker.INFO)
		result := make([]any, 0, len(errs))
		for _, change := range errs {
			apiChange, ok := change.(checker.ApiChange)
			require.True(t, ok)
			require.Equal(t, id, apiChange.Id)
			result = append(result, apiChange.Args[1])
		}
		return result
	}
	// open, openInline, both twice properties, and numberAcceptsInt are not
	// reported: a sibling accepts the value wherever the enum is referenced,
	// in the base for an added value and in the revision for a removed one.
	// Read in reverse, the fixtures remove the value, and openedInRevision is
	// a union closed in the revision.
	reported := []any{
		"integerSibling/anyOf[#/components/schemas/IntegerSibling]",
		"patternSibling/anyOf[#/components/schemas/PatternSibling]",
		"formatSibling/anyOf[#/components/schemas/FormatSibling]",
		"writeOnlySibling/anyOf[#/components/schemas/WriteOnlySibling]",
		"oneOfSibling/oneOf[#/components/schemas/OneOfSibling]",
		"openedInRevision/anyOf[#/components/schemas/OpenedInRevision]",
		"shared1Open/anyOf[#/components/schemas/Shared]",
		"mixed1Open/anyOf[#/components/schemas/Mixed]",
		"integerRejectsFloat/anyOf[#/components/schemas/FloatEnum]",
	}
	require.ElementsMatch(t, reported, properties(base, revision, checker.RequestPropertyEnumValueAddedId))
	require.ElementsMatch(t, reported, properties(revision, base, checker.RequestPropertyEnumValueRemovedId))
}
