package colorize_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/colorize"
	"github.com/stretchr/testify/require"
)

func TestColorMode_Always(t *testing.T) {
	colorMode, err := colorize.NewColorMode("always")
	require.NoError(t, err)
	require.Equal(t, colorMode, colorize.ColorAlways)
}

func TestColorMode_Never(t *testing.T) {
	colorMode, err := colorize.NewColorMode("never")
	require.NoError(t, err)
	require.Equal(t, colorMode, colorize.ColorNever)
}

func TestColorMode_Auto(t *testing.T) {
	colorMode, err := colorize.NewColorMode("auto")
	require.NoError(t, err)
	require.Equal(t, colorMode, colorize.ColorAuto)
}

func TestColorMode_Invalid(t *testing.T) {
	colorMode, err := colorize.NewColorMode("invalid")
	require.Error(t, err)
	require.Equal(t, colorMode, colorize.ColorInvalid)
}

func TestIsColorEnabled(t *testing.T) {
	require.True(t, colorize.IsColorEnabled(colorize.ColorAlways))
	require.False(t, colorize.IsColorEnabled(colorize.ColorNever))
}
