// Package stability parses the x-stability-level extension.
package stability

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/oasdiff/oasdiff/internal/extension"
)

const (
	Extension = "x-stability-level"
	Draft     = "draft"
	Alpha     = "alpha"
	Beta      = "beta"
	Stable    = "stable"
)

// Level returns the stability level that the extensions state, or "" if they
// state none. A value that is not one of the levels is an error that holds
// the value (see Value).
func Level(extensions map[string]any) (string, error) {
	value := extensions[Extension]
	if value == nil {
		return "", nil
	}
	if jsonStabilityRaw, ok := value.(json.RawMessage); ok {
		if err := json.Unmarshal(jsonStabilityRaw, &value); err != nil {
			// bytes that are not valid json are not a level either, and the value
			// is what the message has to report
			return "", &invalidLevel{Value: string(jsonStabilityRaw)}
		}
	}

	stabilityLevel, ok := value.(string)
	if !ok ||
		stabilityLevel != Draft &&
			stabilityLevel != Alpha &&
			stabilityLevel != Beta &&
			stabilityLevel != Stable {
		return "", &invalidLevel{Value: extension.ValueText(value)}
	}

	return stabilityLevel, nil
}

// Normalized returns the level an element with the given label has: stable
// for one that states none.
func Normalized(label string) string {
	if label == "" {
		return Stable
	}
	return label
}

// invalidLevel reports an x-stability-level value that is not one of
// the levels oasdiff knows.
type invalidLevel struct {
	Value string // as written in the spec
}

func (e *invalidLevel) Error() string {
	return fmt.Sprintf("stability level `%s` is not one of `%s`, `%s`, `%s` or `%s`",
		e.Value, Draft, Alpha, Beta, Stable)
}

// Value is the message argument for an error Level
// returned: the value it refused, so that the localized message holds the
// sentence and the argument holds only the value.
func Value(err error) string {
	if invalid, ok := errors.AsType[*invalidLevel](err); ok {
		return invalid.Value
	}
	return err.Error()
}
