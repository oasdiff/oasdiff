package model_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/stretchr/testify/require"
)

// -------------------------------------------------------
// ParseStabilityLevel tests
// -------------------------------------------------------

func TestParseStabilityLevel_Draft(t *testing.T) {
	require.Equal(t, model.StabilityLevelDraft, model.ParseStabilityLevel("draft"))
}

func TestParseStabilityLevel_Alpha(t *testing.T) {
	require.Equal(t, model.StabilityLevelAlpha, model.ParseStabilityLevel("alpha"))
}

func TestParseStabilityLevel_Beta(t *testing.T) {
	require.Equal(t, model.StabilityLevelBeta, model.ParseStabilityLevel("beta"))
}

func TestParseStabilityLevel_Stable(t *testing.T) {
	require.Equal(t, model.StabilityLevelStable, model.ParseStabilityLevel("stable"))
}

func TestParseStabilityLevel_Empty(t *testing.T) {
	require.Equal(t, model.StabilityLevelStable, model.ParseStabilityLevel(""))
}

func TestParseStabilityLevel_Unknown(t *testing.T) {
	require.Equal(t, model.StabilityLevelStable, model.ParseStabilityLevel("unknown"))
}

func TestParseStabilityLevel_Ordering(t *testing.T) {
	require.True(t, model.StabilityLevelStable > model.StabilityLevelBeta)
	require.True(t, model.StabilityLevelBeta > model.StabilityLevelAlpha)
	require.True(t, model.StabilityLevelAlpha > model.StabilityLevelDraft)
	require.True(t, model.StabilityLevelDraft > 0)
}

// -------------------------------------------------------
// IsIncluded tests
// -------------------------------------------------------

// StabilityLevelDraft includes all levels
func TestIsIncluded_DraftThreshold_IncludesAll(t *testing.T) {
	sl := model.StabilityLevelDraft
	require.True(t, sl.IsIncluded("draft"))
	require.True(t, sl.IsIncluded("alpha"))
	require.True(t, sl.IsIncluded("beta"))
	require.True(t, sl.IsIncluded("stable"))
	require.True(t, sl.IsIncluded("")) // empty = stable
}

// StabilityLevelAlpha excludes draft
func TestIsIncluded_AlphaThreshold_ExcludesDraft(t *testing.T) {
	sl := model.StabilityLevelAlpha
	require.False(t, sl.IsIncluded("draft"))
	require.True(t, sl.IsIncluded("alpha"))
	require.True(t, sl.IsIncluded("beta"))
	require.True(t, sl.IsIncluded("stable"))
	require.True(t, sl.IsIncluded(""))
}

// StabilityLevelBeta excludes draft and alpha
func TestIsIncluded_BetaThreshold_ExcludesDraftAndAlpha(t *testing.T) {
	sl := model.StabilityLevelBeta
	require.False(t, sl.IsIncluded("draft"))
	require.False(t, sl.IsIncluded("alpha"))
	require.True(t, sl.IsIncluded("beta"))
	require.True(t, sl.IsIncluded("stable"))
	require.True(t, sl.IsIncluded(""))
}

// StabilityLevelStable excludes draft, alpha, and beta
func TestIsIncluded_StableThreshold_OnlyStable(t *testing.T) {
	sl := model.StabilityLevelStable
	require.False(t, sl.IsIncluded("draft"))
	require.False(t, sl.IsIncluded("alpha"))
	require.False(t, sl.IsIncluded("beta"))
	require.True(t, sl.IsIncluded("stable"))
	require.True(t, sl.IsIncluded(""))
}

// StabilityLevelBeta (default) excludes draft and alpha (original behavior)
func TestIsIncluded_NoneThreshold_ExcludesDraftAndAlpha(t *testing.T) {
	sl := model.StabilityLevelBeta
	require.False(t, sl.IsIncluded("draft"))
	require.False(t, sl.IsIncluded("alpha"))
	require.True(t, sl.IsIncluded("beta"))
	require.True(t, sl.IsIncluded("stable"))
	require.True(t, sl.IsIncluded(""))
}

// -------------------------------------------------------
// Config defaults
// -------------------------------------------------------

func TestDefaultStabilityLevel_IsNone(t *testing.T) {
	require.Equal(t, model.StabilityLevelBeta, model.DefaultStabilityLevel)
}

func TestNewConfig_DefaultStabilityLevel(t *testing.T) {
	config := model.NewConfig(nil, nil)
	require.Equal(t, model.StabilityLevelBeta, config.StabilityLevel)
}
