package diff

import (
	"maps"
	"strconv"

	"github.com/getkin/kin-openapi/openapi3"
)

// keepUncovered compares a declared key with its fallback, keeping only
// additions or deletions that have no matching fallback.
func keepUncovered[T any](keys []string, declared map[string]T, fallback func(string) (T, bool), compare func(string, T, T) error) ([]string, error) {
	remaining := make([]string, 0, len(keys))
	for _, key := range keys {
		value, covered := fallback(key)
		if !covered {
			remaining = append(remaining, key)
			continue
		}
		if err := compare(key, declared[key], value); err != nil {
			return nil, err
		}
	}
	return remaining, nil
}

// compareCoveredMediaTypes compares added and removed media types with the most specific matching wildcard on the other side.
func (d *ContentDiff) compareCoveredMediaTypes(config *Config, state *state, base, revision openapi3.Content) error {
	if len(d.MediaTypeAdded)+len(d.MediaTypeDeleted) == 0 {
		return nil
	}

	projected := *d
	projected.MediaTypeModified = maps.Clone(d.MediaTypeModified)
	compare := func(key string, left, right *openapi3.MediaType) error {
		change, err := getMediaTypeDiff(config, state, key, key, left, right)
		if change != nil {
			projected.MediaTypeModified[key] = change
		}
		return err
	}
	var err error
	projected.MediaTypeDeleted, err = keepUncovered(d.MediaTypeDeleted, base, mediaTypeFallback(revision), compare)
	if err != nil {
		return err
	}
	projected.MediaTypeAdded, err = keepUncovered(d.MediaTypeAdded, revision, mediaTypeFallback(base), func(key string, right, left *openapi3.MediaType) error {
		return compare(key, left, right)
	})
	if err != nil {
		return err
	}
	if len(projected.MediaTypeAdded) != len(d.MediaTypeAdded) || len(projected.MediaTypeDeleted) != len(d.MediaTypeDeleted) {
		d.compatibility = &projected
	}
	return nil
}

// mediaTypeFallback finds the most specific wildcard for a missing media type.
func mediaTypeFallback(content openapi3.Content) func(string) (*openapi3.MediaType, bool) {
	return func(key string) (*openapi3.MediaType, bool) {
		mediaType := content.Get(key)
		return mediaType, mediaType != nil
	}
}

// compareCoveredResponses compares explicit status codes with matching ranges and carries over media type comparisons.
func (d *ResponsesDiff) compareCoveredResponses(config *Config, state *state, base, revision *openapi3.Responses) error {
	projected := *d
	projected.Modified = maps.Clone(d.Modified)
	changed := false
	for key, response := range d.Modified {
		if response.ContentDiff != nil && response.ContentDiff.compatibility != nil {
			copy := *response
			copy.ContentDiff = response.ContentDiff.compatibility
			projected.Modified[key] = &copy
			changed = true
		}
	}
	compare := func(key string, left, right *openapi3.ResponseRef) error {
		baseResponse, err := derefResponse(left)
		if err != nil {
			return err
		}
		revisionResponse, err := derefResponse(right)
		if err != nil {
			return err
		}
		change, err := diffResponseValues(config, state, baseResponse, revisionResponse)
		if change != nil {
			if change.ContentDiff != nil && change.ContentDiff.compatibility != nil {
				change.ContentDiff = change.ContentDiff.compatibility
			}
			projected.Modified[key] = change
		}
		return err
	}
	var err error
	projected.Deleted, err = keepUncovered(d.Deleted, base.Map(), responseFallback(revision), compare)
	if err != nil {
		return err
	}
	projected.Added, err = keepUncovered(d.Added, revision.Map(), responseFallback(base), func(key string, right, left *openapi3.ResponseRef) error {
		return compare(key, left, right)
	})
	if err != nil {
		return err
	}
	if changed || len(projected.Added) != len(d.Added) || len(projected.Deleted) != len(d.Deleted) {
		d.compatibility = &projected
	}
	return nil
}

// responseFallback matches a status code to its range. A default response may describe unrelated errors.
func responseFallback(responses *openapi3.Responses) func(string) (*openapi3.ResponseRef, bool) {
	return func(key string) (*openapi3.ResponseRef, bool) {
		code, err := strconv.Atoi(key)
		if err != nil || len(key) != 3 || code < 100 || code >= 600 {
			return nil, false
		}
		response := responses.Status(code)
		return response, response != nil
	}
}

// ForCompatibility returns the operation changes after accounting for
// wildcard fallbacks. The structural diff remains available unchanged.
func (d *MethodDiff) ForCompatibility() *MethodDiff {
	var request *ContentDiff
	if d.RequestBodyDiff != nil && d.RequestBodyDiff.ContentDiff != nil {
		request = d.RequestBodyDiff.ContentDiff.compatibility
	}
	var responses *ResponsesDiff
	if d.ResponsesDiff != nil {
		responses = d.ResponsesDiff.compatibility
	}
	if request == nil && responses == nil {
		return d
	}

	projected := *d
	if request != nil {
		body := *d.RequestBodyDiff
		body.ContentDiff = request
		projected.RequestBodyDiff = &body
	}
	if responses != nil {
		projected.ResponsesDiff = responses
	}
	return &projected
}
