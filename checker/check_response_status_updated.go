package checker

import (
	"strconv"
	"strings"

	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseSuccessStatusRemovedId    = "response-success-status-removed"
	ResponseNonSuccessStatusRemovedId = "response-non-success-status-removed"
	ResponseSuccessStatusAddedId      = "response-success-status-added"
	ResponseNonSuccessStatusAddedId   = "response-non-success-status-added"
)

func ResponseSuccessStatusUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	success := func(status int) bool {
		return status >= 200 && status <= 299
	}

	return responseStatusUpdated(diffReport, operationsSources, config, success, ResponseSuccessStatusRemovedId)
}

func ResponseNonSuccessStatusUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	notSuccess := func(status int) bool {
		return status < 200 || status > 299
	}

	return responseStatusUpdated(diffReport, operationsSources, config, notSuccess, ResponseNonSuccessStatusRemovedId)
}

func responseStatusUpdated(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config, filter func(int) bool, id string) Changes {
	result := make(Changes, 0)
	if diffReport.PathsDiff == nil {
		return result
	}
	for path, pathItem := range diffReport.PathsDiff.Modified {
		if pathItem.OperationsDiff == nil {
			continue
		}
		for operation, methodDiff := range pathItem.OperationsDiff.Modified {
			if methodDiff.ResponsesDiff == nil {
				continue
			}
			if methodDiff.ResponsesDiff.Modified == nil {
				continue
			}
			opInfo := diffwalk.NewOpInfoFromDiff(config, methodDiff, operationsSources, operation, path)
			for _, responseStatus := range methodDiff.ResponsesDiff.Deleted {
				status, err := strconv.Atoi(responseStatus)
				if err != nil {
					continue
				}

				if filter(status) {
					baseSource := location.ResponseSource(operationsSources, methodDiff.Base, responseStatus)
					var revisionSource *Source
					result = append(result, opInfo.NewApiChange(
						id,
						[]any{responseStatus},
						"",
					).WithSources(baseSource, revisionSource))
				}
			}

			for _, responseStatus := range methodDiff.ResponsesDiff.Added {
				addedId := strings.Replace(id, "removed", "added", 1)
				status, err := strconv.Atoi(responseStatus)
				if err != nil {
					continue
				}

				if filter(status) {
					var baseSource *Source
					revisionSource := location.ResponseSource(operationsSources, methodDiff.Revision, responseStatus)
					result = append(result, opInfo.NewApiChange(
						addedId,
						[]any{responseStatus},
						"",
					).WithSources(baseSource, revisionSource))
				}
			}
		}
	}
	return result
}
