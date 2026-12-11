package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/nullchange"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseHeaderBecameNullableId    = "response-header-became-nullable"
	ResponseHeaderBecameNotNullableId = "response-header-became-not-nullable"
)

// ResponseHeaderBecameNullableCheck reports a nullability change on a response
// header's schema, the response-header mirror of ResponsePropertyBecameNullableCheck.
// A response header becoming nullable means a client that never expected a null
// value can now receive one (breaking); becoming not-nullable narrows the
// server's output and is safe (info).
func ResponseHeaderBecameNullableCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedResponseHeaders(diffReport, operationsSources, config, func(h diffwalk.HeaderInfo) {
		if id, comment := nullchange.ChangeId(nil, h.HeaderDiff.SchemaDiff, ResponseHeaderBecameNullableId, ResponseHeaderBecameNotNullableId); id != "" {
			baseSource, revisionSource := location.HeaderSources(operationsSources, h.OpInfo.Operations, h.ResponseDiff, h.HeaderDiff)
			result = append(result, h.NewChange(
				id,
				[]any{h.HeaderName, h.ResponseStatus},
				comment,
			).WithSources(baseSource, revisionSource))
		}
	})
	return result
}
