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
