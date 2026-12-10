package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseHeaderBecameOptionalId = "response-header-became-optional"
)

func ResponseHeaderBecameOptionalCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedResponseHeaders(diffReport, operationsSources, config, func(h diffwalk.HeaderInfo) {
		requiredDiff := h.HeaderDiff.RequiredDiff
		if requiredDiff == nil {
			return
		}
		if requiredDiff.From != true {
			return
		}

		baseSource, revisionSource := location.HeaderSources(operationsSources, h.OpInfo.Operations, h.ResponseDiff, h.HeaderDiff)
		result = append(result, h.OpInfo.NewApiChange(
			ResponseHeaderBecameOptionalId,
			[]any{h.HeaderName, h.ResponseStatus},
			"",
		).WithSources(baseSource, revisionSource))
	})
	return result
}
