package stability

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// bytes that are not valid json report the bytes. The diff marshals an
// extension before any check runs, so this value cannot arrive from a spec,
// only from a caller that builds the extensions itself.
func TestLevel_InvalidJson(t *testing.T) {
	_, err := Level(map[string]any{diff.XStabilityLevelExtension: json.RawMessage(`{"unterminated":`)})
	invalid, ok := errors.AsType[*invalidLevel](err)
	require.True(t, ok, "expected an invalidLevel, got %v", err)
	require.Equal(t, `"{\"unterminated\":"`, invalid.Value)
}

// A level that is not one of the four is reported as it is written, quoted
// when it is a string, so that an empty or space-padded level is visible.
func TestLevel_InvalidValueIsQuoted(t *testing.T) {
	for _, test := range []struct {
		value string // the level as json
		want  string
	}{
		{value: `"ga"`, want: `"ga"`},
		{value: `""`, want: `""`},
		{value: `" beta"`, want: `" beta"`},
		{value: `1`, want: "1"},
	} {
		_, err := Level(map[string]any{diff.XStabilityLevelExtension: json.RawMessage(test.value)})
		require.Error(t, err, test.value)
		require.Equal(t, test.want, Value(err))
	}
}
