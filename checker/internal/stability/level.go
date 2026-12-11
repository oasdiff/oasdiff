package stability

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"

	"github.com/oasdiff/oasdiff/checker/internal/extension"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// Level returns the stability level that the extensions state, or "" if they
// state none. A value that is not one of the levels is an error that holds
// the value (see Value).
func Level(i map[string]any) (string, error) {
	if i == nil || i[diff.XStabilityLevelExtension] == nil {
		return "", nil
	}
	value := i[diff.XStabilityLevelExtension]
	if jsonStabilityRaw, ok := value.(json.RawMessage); ok {
		if err := json.Unmarshal(jsonStabilityRaw, &value); err != nil {
			// bytes that are not valid json are not a level either, and the value
			// is what the message has to report
			return "", &invalidLevel{Value: strconv.Quote(string(jsonStabilityRaw))}
		}
	}

	stabilityLevel, ok := value.(string)
	if !ok {
		return "", &invalidLevel{Value: extension.ValueText(value)}
	}

	if stabilityLevel != model.StabilityDraft &&
		stabilityLevel != model.StabilityAlpha &&
		stabilityLevel != model.StabilityBeta &&
		stabilityLevel != model.StabilityStable {
		return "", &invalidLevel{Value: strconv.Quote(stabilityLevel)}
	}

	return stabilityLevel, nil
}

// Normalized returns the level an element with the given label has: stable
// for one that states none.
func Normalized(label string) string {
	if label == "" {
		return model.StabilityStable
	}
	return label
}

// invalidLevel reports an x-stability-level value that is not one of
// the levels oasdiff knows.
type invalidLevel struct {
	// Value is the value the message reports, quoted when it is a string, so
	// that an empty or space-padded level is visible in every output format.
	Value string
}

func (e *invalidLevel) Error() string {
	return fmt.Sprintf("stability level %s is not one of %s, %s, %s or %s",
		e.Value, model.StabilityDraft, model.StabilityAlpha, model.StabilityBeta, model.StabilityStable)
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
