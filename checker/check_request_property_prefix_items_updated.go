package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyPrefixItemsAddedId       = "request-body-prefix-items-added"
	RequestBodyPrefixItemsRemovedId     = "request-body-prefix-items-removed"
	RequestPropertyPrefixItemsAddedId   = "request-property-prefix-items-added"
	RequestPropertyPrefixItemsRemovedId = "request-property-prefix-items-removed"

	// Shared by the request and response prefixItems checks. A position no
	// prefixItems entry covers is governed by items, so an added entry may
	// constrain a position that was open or open one that items closed, and
	// the two schemas cannot be ordered. The direction is undetermined.
	PrefixItemsChangedCommentId = "prefix-items-changed-warning-comment"
)

func RequestPropertyPrefixItemsUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if values.PrefixItemsChanged(info.SchemaDiff) {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "prefixItems")
			if len(info.SchemaDiff.PrefixItemsDiff.Added) > 0 {
				result = append(result, info.NewChange(RequestBodyPrefixItemsAddedId, []any{info.SchemaDiff.PrefixItemsDiff.Added.String()}, PrefixItemsChangedCommentId).
					WithSources(nil, revisionSource))
			}
			if len(info.SchemaDiff.PrefixItemsDiff.Deleted) > 0 {
				result = append(result, info.NewChange(RequestBodyPrefixItemsRemovedId, []any{info.SchemaDiff.PrefixItemsDiff.Deleted.String()}, PrefixItemsChangedCommentId).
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
				result = append(result, p.NewChange(RequestPropertyPrefixItemsAddedId, []any{p.PropertyDiff.PrefixItemsDiff.Added.String(), propName}, PrefixItemsChangedCommentId).
					WithSources(nil, propRevisionSource))
			}
			if len(p.PropertyDiff.PrefixItemsDiff.Deleted) > 0 {
				result = append(result, p.NewChange(RequestPropertyPrefixItemsRemovedId, []any{p.PropertyDiff.PrefixItemsDiff.Deleted.String(), propName}, PrefixItemsChangedCommentId).
					WithSources(propBaseSource, nil))
			}
		})
	})

	return result
}
