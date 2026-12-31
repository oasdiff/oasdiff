package model_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/stretchr/testify/require"
)

var apiChange = model.ApiChange{
	Id:          "change_id",
	Args:        []any{},
	Comment:     "comment_id",
	Level:       rules.ERR,
	Operation:   "GET",
	OperationId: "123",
	Path:        "/test",
	CommonChange: model.CommonChange{
		BaseSource:     location.NewSource("base.yaml", 10, 5),
		RevisionSource: location.NewSource("revision.yaml", 12, 7),
	},
}

func TestApiChange(t *testing.T) {
	require.Equal(t, "paths", apiChange.GetSection())
	require.Equal(t, "change_id", apiChange.GetId())
	require.Equal(t, "comment", apiChange.GetComment(MockLocalizer))
	require.Equal(t, rules.ERR, apiChange.GetLevel())
	require.Equal(t, "GET", apiChange.GetOperation())
	require.Equal(t, "123", apiChange.GetOperationId())
	require.Equal(t, "/test", apiChange.GetPath())

	// Test new BaseSource and RevisionSource methods
	baseSource := apiChange.GetBaseSource()
	require.Equal(t, "base.yaml", baseSource.File)
	require.Equal(t, 10, baseSource.Line)
	require.Equal(t, 5, baseSource.Column)
	require.NotEmpty(t, baseSource)

	revisionSource := apiChange.GetRevisionSource()
	require.Equal(t, "revision.yaml", revisionSource.File)
	require.Equal(t, 12, revisionSource.Line)
	require.Equal(t, 7, revisionSource.Column)
	require.NotEmpty(t, revisionSource)

}

func MockLocalizer(originalKey string, args ...any) string {
	switch originalKey {
	case "change_id":
		return "This is a breaking change."
	case "comment_id":
		return "comment"
	default:
		return originalKey
	}

}

func TestApiChange_MatchIgnore(t *testing.T) {
	require.True(t, apiChange.MatchIgnore("/test", "error at revision.yaml, in api get /test this is a breaking change. [change_id]. comment", MockLocalizer))
}

// Details that a caller sets replace those of the check, as they are.
func TestApiChange_ReplacedDetails(t *testing.T) {
	change := model.PrependDetail(apiChange, "media-type-detail", "application/json")
	change.Details = "(team: billing)"
	require.Equal(t, "This is a breaking change. (team: billing)", change.GetUncolorizedText(MockLocalizer))
}

func TestApiChangeWithSources_DirectConstruction(t *testing.T) {
	// Test direct construction of ApiChange with BaseSource and RevisionSource
	baseSource := location.NewSource("base.yaml", 10, 5)
	revisionSource := location.NewSource("revision.yaml", 12, 7)

	change := model.ApiChange{
		Id:        "test-id",
		Args:      []any{"arg1"},
		Comment:   "test comment",
		Level:     rules.INFO,
		Operation: "GET",
		Path:      "/test",
		CommonChange: model.CommonChange{
			BaseSource:     baseSource,
			RevisionSource: revisionSource,
		},
	}

	// Test that the new fields are set correctly
	require.Equal(t, baseSource, change.GetBaseSource())
	require.Equal(t, revisionSource, change.GetRevisionSource())
	require.NotEmpty(t, change.GetBaseSource())
	require.NotEmpty(t, change.GetRevisionSource())
	require.Equal(t, "base.yaml", change.GetBaseSource().File)
	require.Equal(t, 10, change.GetBaseSource().Line)
	require.Equal(t, 5, change.GetBaseSource().Column)
	require.Equal(t, "revision.yaml", change.GetRevisionSource().File)
	require.Equal(t, 12, change.GetRevisionSource().Line)
	require.Equal(t, 7, change.GetRevisionSource().Column)
}
