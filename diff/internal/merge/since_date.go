package merge

import (
	"encoding/json"
	"fmt"

	"cloud.google.com/go/civil"
	"github.com/getkin/kin-openapi/openapi3"
)

const SinceDateExtension = "x-since-date"

// defaultSinceDate is the x-since-date of an operation that declares none.
var defaultSinceDate = civil.Date{Year: 2000, Month: 1, Day: 1}

func sinceDateFrom(pathItem openapi3.PathItem, operation openapi3.Operation) (civil.Date, error) {
	since, _, err := getSinceDate(pathItem.Extensions)
	if err != nil {
		return defaultSinceDate, err
	}
	opSince, ok, err := getSinceDate(operation.Extensions)
	if err != nil {
		return defaultSinceDate, err
	}
	if ok {
		since = opSince
	}
	return since, nil
}

func getSinceDate(extensions map[string]any) (civil.Date, bool, error) {
	value, ok := extensions[SinceDateExtension]
	if !ok {
		return defaultSinceDate, false, nil
	}
	if raw, ok := value.(json.RawMessage); ok {
		if err := json.Unmarshal(raw, &value); err != nil {
			return civil.Date{}, false, fmt.Errorf("%s is not valid JSON: %w", raw, err)
		}
	}

	since, ok := value.(string)
	if !ok {
		return civil.Date{}, false, fmt.Errorf("%v is not a date in YYYY-MM-DD format", value)
	}
	date, err := civil.ParseDate(since)
	if err != nil {
		return civil.Date{}, false, fmt.Errorf("%q is not a date in YYYY-MM-DD format", since)
	}

	return date, true, nil
}
