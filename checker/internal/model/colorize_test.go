package model_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/stretchr/testify/require"
)

func TestColorMode_Always(t *testing.T) {
	colorMode, err := model.NewColorMode("always")
	require.NoError(t, err)
	require.Equal(t, colorMode, model.ColorAlways)
}

func TestColorMode_Never(t *testing.T) {
	colorMode, err := model.NewColorMode("never")
	require.NoError(t, err)
	require.Equal(t, colorMode, model.ColorNever)
}

func TestColorMode_Auto(t *testing.T) {
	colorMode, err := model.NewColorMode("auto")
	require.NoError(t, err)
	require.Equal(t, colorMode, model.ColorAuto)
}

func TestColorMode_Invalid(t *testing.T) {
	colorMode, err := model.NewColorMode("invalid")
	require.Error(t, err)
	require.Equal(t, colorMode, model.ColorInvalid)
}

func TestIsColorEnabled(t *testing.T) {
	require.True(t, model.IsColorEnabled(model.ColorAlways))
	require.False(t, model.IsColorEnabled(model.ColorNever))
}
