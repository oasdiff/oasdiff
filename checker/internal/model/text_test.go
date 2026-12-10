package model_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/stretchr/testify/require"
)

func TestInterfaceToString_Nil(t *testing.T) {
	require.Equal(t, "undefined", model.InterfaceToString(nil))
}

func TestInterfaceToString_String(t *testing.T) {
	require.Equal(t, "hello", model.InterfaceToString("hello"))
}

func TestInterfaceToString_StringList(t *testing.T) {
	require.Equal(t, "a, b, c", model.InterfaceToString([]string{"a", "b", "c"}))
}

func TestInterfaceToString_Int(t *testing.T) {
	require.Equal(t, "42", model.InterfaceToString(42))
}

func TestInterfaceToString_Uint64(t *testing.T) {
	require.Equal(t, "100", model.InterfaceToString(uint64(100)))
}

func TestInterfaceToString_Float64(t *testing.T) {
	require.Equal(t, "3.14", model.InterfaceToString(3.14))
}

func TestInterfaceToString_Bool(t *testing.T) {
	require.Equal(t, "true", model.InterfaceToString(true))
	require.Equal(t, "false", model.InterfaceToString(false))
}

func TestInterfaceToString_Fallback(t *testing.T) {
	// A type not explicitly handled falls through to fmt.Sprintf("%v", arg)
	require.Equal(t, "[1 2 3]", model.InterfaceToString([]int{1, 2, 3}))
}
