package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// removing an enum value from a response property
func TestResponsePropertyEnumValueRemoved(t *testing.T) {
	s1, err := open("../data/checker/response_property_enum_added_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/response_property_enum_added_base.yaml")
	require.NoError(t, err)

	s2.Spec.Components.Schemas["GroupView"].Value.Properties["data"].Value.Properties["typeEnum"].Value.Enum = []any{"TYPE1"}

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.ResponseParameterEnumValueRemovedCheck), d, osm, checker.INFO)
	requireSingleApiChange(t, checker.ApiChange{
		Id:          checker.ResponsePropertyEnumValueRemovedId,
		Args:        []any{"TYPE2", "data/typeEnum", "200"},
		Operation:   "POST",
		Path:        "/api/v1.0/groups",
		OperationId: "createOneGroup",
	}, errs)
}

// removing an enum value from a response write-only property
func TestResponseWriteOnlyPropertyEnumValueRemoved(t *testing.T) {
	s1, err := open("../data/checker/response_property_enum_added_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/response_property_enum_added_base.yaml")
	require.NoError(t, err)

	s2.Spec.Components.Schemas["GroupView"].Value.Properties["data"].Value.Properties["writeOnlyEnum"].Value.Enum = []any{"TYPE1"}

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.ResponseParameterEnumValueRemovedCheck), d, osm, checker.INFO)
	requireSingleApiChange(t, checker.ApiChange{
		Id:          checker.ResponsePropertyEnumValueRemovedId,
		Args:        []any{"TYPE2", "data/writeOnlyEnum", "200"},
		Operation:   "POST",
		Path:        "/api/v1.0/groups",
		OperationId: "createOneGroup",
	}.WithAdjustments(checker.Guarded(checker.GuardWriteOnly)), errs)
}

// removing an enum value that a sibling anyOf branch still accepts
func TestResponsePropertyEnumValueRemovedOpenUnion(t *testing.T) {
	// The fixtures of TestResponsePropertyEnumValueAddedOpenUnion, read in
	// reverse: the value is removed, and openedInRevision is a union closed in
	// the revision.
	s1, err := open("../data/checker/response_property_enum_open_union_revision.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/response_property_enum_open_union_base.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.ResponseParameterEnumValueRemovedCheck), d, osm, checker.INFO)

	properties := make([]any, 0, len(errs))
	for _, change := range errs {
		apiChange, ok := change.(checker.ApiChange)
		require.True(t, ok)
		properties = append(properties, apiChange.Args[1])
	}
	// open, openInline, both twice properties, and numberAcceptsInt are not
	// reported: a revision sibling still accepts the removed value wherever
	// the enum is referenced.
	require.ElementsMatch(t, []any{
		"integerSibling/anyOf[#/components/schemas/IntegerSibling]",
		"patternSibling/anyOf[#/components/schemas/PatternSibling]",
		"formatSibling/anyOf[#/components/schemas/FormatSibling]",
		"writeOnlySibling/anyOf[#/components/schemas/WriteOnlySibling]",
		"oneOfSibling/oneOf[#/components/schemas/OneOfSibling]",
		"openedInRevision/anyOf[#/components/schemas/OpenedInRevision]",
		"shared1Open/anyOf[#/components/schemas/Shared]",
		"mixed1Open/anyOf[#/components/schemas/Mixed]",
		"integerRejectsFloat/anyOf[#/components/schemas/FloatEnum]",
	}, properties)
}
