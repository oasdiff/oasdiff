package model_test

import (
	"slices"
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/stretchr/testify/require"
)

var changes = model.Changes{
	model.ApiChange{
		Id:        "api-deleted",
		Level:     rules.ERR,
		Operation: "GET",
		Path:      "/test",
	},
	model.ApiChange{
		Id:        "api-added",
		Level:     rules.INFO,
		Operation: "GET",
		Path:      "/test",
	},
	model.ComponentChange{
		Id:    "component-added",
		Level: rules.INFO,
	},
	model.SecurityChange{
		Id:    "security-added",
		Level: rules.INFO,
	},
}

func TestChanges_Sort(t *testing.T) {
	slices.SortFunc(changes, model.CompareChanges)
}

func TestChanges_IsBreaking(t *testing.T) {
	for _, c := range changes {
		require.True(t, c.IsBreaking() == (c.GetLevel() != rules.INFO))
	}
}

func TestChanges_Count(t *testing.T) {
	lc := changes.GetLevelCount()
	require.Equal(t, 3, lc[rules.INFO])
	require.Equal(t, 0, lc[rules.WARN])
	require.Equal(t, 1, lc[rules.ERR])
}

func TestIsEmpty_EmptyIncludeWarns(t *testing.T) {
	bcErrors := model.Changes{}
	require.False(t, bcErrors.HasLevelOrHigher(rules.WARN))
}

func TestIsEmpty_EmptyExcludeWarns(t *testing.T) {
	bcErrors := model.Changes{}
	require.False(t, bcErrors.HasLevelOrHigher(rules.ERR))
}

func TestIsEmpty_OneErrIncludeWarns(t *testing.T) {
	bcErrors := model.Changes{
		model.ApiChange{Level: rules.ERR},
	}
	require.True(t, bcErrors.HasLevelOrHigher(rules.WARN))
}

func TestIsEmpty_OneErrExcludeWarns(t *testing.T) {
	bcErrors := model.Changes{
		model.ApiChange{Level: rules.ERR},
	}
	require.True(t, bcErrors.HasLevelOrHigher(rules.ERR))
}

func TestIsEmpty_OneWarnIncludeWarns(t *testing.T) {
	bcErrors := model.Changes{
		model.ApiChange{Level: rules.WARN},
	}
	require.True(t, bcErrors.HasLevelOrHigher(rules.WARN))
}

func TestIsEmpty_OneWarnExcludeWarns(t *testing.T) {
	bcErrors := model.Changes{
		model.ApiChange{Level: rules.WARN},
	}
	require.False(t, bcErrors.HasLevelOrHigher(rules.ERR))
}

func TestCompareChanges_ByArgsLength(t *testing.T) {
	a := model.ApiChange{
		Id:        "test",
		Level:     rules.ERR,
		Operation: "GET",
		Path:      "/test",
		Args:      []any{"a"},
	}
	b := model.ApiChange{
		Id:        "test",
		Level:     rules.ERR,
		Operation: "GET",
		Path:      "/test",
		Args:      []any{"a", "b"},
	}
	result := model.CompareChanges(a, b)
	require.Less(t, result, 0)
}

func TestCompareChanges_ByArgsValue(t *testing.T) {
	a := model.ApiChange{
		Id:        "test",
		Level:     rules.ERR,
		Operation: "GET",
		Path:      "/test",
		Args:      []any{"a"},
	}
	b := model.ApiChange{
		Id:        "test",
		Level:     rules.ERR,
		Operation: "GET",
		Path:      "/test",
		Args:      []any{"b"},
	}
	result := model.CompareChanges(a, b)
	require.Less(t, result, 0)
}

func TestCompareChanges_Equal(t *testing.T) {
	a := model.ApiChange{
		Id:        "test",
		Level:     rules.ERR,
		Operation: "GET",
		Path:      "/test",
		Args:      []any{"a"},
	}
	b := model.ApiChange{
		Id:        "test",
		Level:     rules.ERR,
		Operation: "GET",
		Path:      "/test",
		Args:      []any{"a"},
	}
	result := model.CompareChanges(a, b)
	require.Equal(t, 0, result)
}

// Two changes that differ only in their media type are different changes, so
// they must not sort as equal: their order would then follow map iteration.
func TestCompareChanges_Details(t *testing.T) {
	json := model.ApiChange{Id: "change_id", Operation: "POST", Path: "/pets", Details: "(media type: application/json)"}
	xml := model.ApiChange{Id: "change_id", Operation: "POST", Path: "/pets", Details: "(media type: application/xml)"}

	require.Negative(t, model.CompareChanges(json, xml))
	require.Positive(t, model.CompareChanges(xml, json))
}
