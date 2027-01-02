package stability

import (
	"encoding/json"
	"errors"
	"testing"
)

// bytes that are not valid json report the bytes. The diff marshals an
// extension before any check runs, so this value cannot arrive from a spec,
// only from a caller that builds the extensions itself.
func TestLevel_InvalidJson(t *testing.T) {
	const raw = `{"unterminated":`
	_, err := Level(map[string]any{Extension: json.RawMessage(raw)})
	invalid, ok := errors.AsType[*invalidLevel](err)
	if !ok || invalid.Value != raw {
		t.Fatalf("Level() error = %v, want an invalidLevel with value %q", err, raw)
	}
}

// A level that is not one of the four is reported as it is written.
func TestLevel_InvalidValue(t *testing.T) {
	for _, test := range []struct {
		value string // the level as json
		want  string
	}{
		{value: `"ga"`, want: "ga"},
		{value: `""`, want: ""},
		{value: `" beta"`, want: " beta"},
		{value: `1`, want: "1"},
		{value: `{"level":"beta"}`, want: `{"level":"beta"}`},
	} {
		_, err := Level(map[string]any{Extension: json.RawMessage(test.value)})
		if err == nil {
			t.Fatalf("Level(%s) accepted an invalid level", test.value)
		}
		if got := Value(err); got != test.want {
			t.Errorf("Level(%s) error argument = %q, want %q", test.value, got, test.want)
		}
	}
}
