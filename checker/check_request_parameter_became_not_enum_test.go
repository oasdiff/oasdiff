package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/stretchr/testify/require"
)

// removing the enum keyword from a request parameter, or from a property of one, accepts every value accepted before
func TestRequestParameterBecameNotEnum(t *testing.T) {
	changes := append(
		checkChanges(t, checker.RequestParameterBecameNotEnumCheck, enumRemovedEntirelyBase, enumRemovedEntirelyRevision),
		checkChanges(t, checker.RequestParameterPropertyBecameNotEnumCheck, enumRemovedEntirelyBase, enumRemovedEntirelyRevision)...)
	requireApiChanges(t, []checker.ApiChange{
		{
			Id:          checker.RequestParameterBecameNotEnumId,
			Args:        []any{"query", "status"},
			Operation:   "GET",
			Path:        "/pets",
			OperationId: "listPets",
		},
		{
			Id:          checker.RequestParameterPropertyBecameNotEnumId,
			Args:        []any{"origin", "query", "filter"},
			Operation:   "GET",
			Path:        "/pets",
			OperationId: "listPets",
		},
	}, changes)
	for _, c := range changes {
		require.Equal(t, checker.INFO, c.GetLevel())
	}
	require.Equal(t, "removed the enum constraint from the `query` request parameter `status`", requireChange(t, changes, checker.RequestParameterBecameNotEnumId).GetUncolorizedText(checker.NewDefaultLocalizer()))
	require.Equal(t, "removed the enum constraint from the property `origin` of the `query` request parameter `filter`", requireChange(t, changes, checker.RequestParameterPropertyBecameNotEnumId).GetUncolorizedText(checker.NewDefaultLocalizer()))
}

func TestRequestParameterBecameNotEnum_EnumAdded(t *testing.T) {
	require.Empty(t, checkChanges(t, checker.RequestParameterBecameNotEnumCheck, enumRemovedEntirelyRevision, enumRemovedEntirelyBase))
	require.Empty(t, checkChanges(t, checker.RequestParameterPropertyBecameNotEnumCheck, enumRemovedEntirelyRevision, enumRemovedEntirelyBase))
}

// removing the enum keyword is one change, not one removed value per enum entry
func TestRequestParameterEnumValueUpdated_EnumRemovedEntirely(t *testing.T) {
	require.Empty(t, checkChanges(t, checker.RequestParameterEnumValueUpdatedCheck, enumRemovedEntirelyBase, enumRemovedEntirelyRevision))
	require.Empty(t, checkChanges(t, checker.RequestParameterPropertyEnumValueUpdatedCheck, enumRemovedEntirelyBase, enumRemovedEntirelyRevision))
}

// adding an enum keyword to a parameter or a property of one is one narrowing change,
// not one added value per enum entry
func TestRequestParameterEnumValueUpdated_EnumAddedEntirely(t *testing.T) {
	require.Empty(t, checkChanges(t, checker.RequestParameterEnumValueUpdatedCheck, enumRemovedEntirelyRevision, enumRemovedEntirelyBase))
	require.Empty(t, checkChanges(t, checker.RequestParameterPropertyEnumValueUpdatedCheck, enumRemovedEntirelyRevision, enumRemovedEntirelyBase))
}

const (
	enumRemovedEntirelyBase     = "../data/checker/enum_removed_entirely_base.yaml"
	enumRemovedEntirelyRevision = "../data/checker/enum_removed_entirely_revision.yaml"
)
