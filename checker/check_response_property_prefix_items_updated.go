package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseBodyPrefixItemsAddedId       = "response-body-prefix-items-added"
	ResponseBodyPrefixItemsRemovedId     = "response-body-prefix-items-removed"
	ResponsePropertyPrefixItemsAddedId   = "response-property-prefix-items-added"
	ResponsePropertyPrefixItemsRemovedId = "response-property-prefix-items-removed"
)

func ResponsePropertyPrefixItemsUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedResponseSchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if values.PrefixItemsChanged(info.SchemaDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "prefixItems")
			if len(info.SchemaDiff.PrefixItemsDiff.Added) > 0 {
				result = append(result, info.NewChange(ResponseBodyPrefixItemsAddedId, []any{info.SchemaDiff.PrefixItemsDiff.Added.String(), info.ResponseStatus}, PrefixItemsChangedCommentId).
					WithSources(nil, revisionSource))
			}
			if len(info.SchemaDiff.PrefixItemsDiff.Deleted) > 0 {
				result = append(result, info.NewChange(ResponseBodyPrefixItemsRemovedId, []any{info.SchemaDiff.PrefixItemsDiff.Deleted.String(), info.ResponseStatus}, PrefixItemsChangedCommentId).
					WithSources(baseSource, nil))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			if !values.PrefixItemsChanged(p.PropertyDiff) {
				return
			}
			propName := p.FullName()
			propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "prefixItems")

			if len(p.PropertyDiff.PrefixItemsDiff.Added) > 0 {
				result = append(result, p.NewChange(ResponsePropertyPrefixItemsAddedId, []any{p.PropertyDiff.PrefixItemsDiff.Added.String(), propName, info.ResponseStatus}, PrefixItemsChangedCommentId).
					WithSources(nil, propRevisionSource))
			}
			if len(p.PropertyDiff.PrefixItemsDiff.Deleted) > 0 {
				result = append(result, p.NewChange(ResponsePropertyPrefixItemsRemovedId, []any{p.PropertyDiff.PrefixItemsDiff.Deleted.String(), propName, info.ResponseStatus}, PrefixItemsChangedCommentId).
					WithSources(propBaseSource, nil))
			}
		})
	})

	return result
}
