package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

// singleSchemaKeyword is a schema keyword whose value is one schema, such as
// `not`. Keywords that hold a list or a map of schemas, such as `allOf` and
// `patternProperties`, are not of this kind.
type singleSchemaKeyword struct {
	keyword string // as written in a schema, e.g. "propertyNames"
	idName  string // id segment, e.g. "property-names"
	diff    func(*diff.SchemaDiff) *diff.SchemaDiff
	// reportedElsewhere holds for a change of the keyword that other rules
	// report. It is nil when there is none.
	reportedElsewhere func(*diff.SchemaDiff) bool
}

var (
	notKeyword = singleSchemaKeyword{"not", "not", func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.NotDiff }, nil}

	propertyNamesKeyword = singleSchemaKeyword{"propertyNames", "property-names", func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.PropertyNamesDiff }, nil}

	unevaluatedItemsKeyword = singleSchemaKeyword{"unevaluatedItems", "unevaluated-items", func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.UnevaluatedItemsDiff }, nil}
	// unevaluatedProperties with false on either side is left to the
	// unevaluated-properties-narrowed and -widened rules.
	unevaluatedPropertiesKeyword = singleSchemaKeyword{"unevaluatedProperties", "unevaluated-properties", func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.UnevaluatedPropertiesDiff }, extraKeysUnevaluatedProperties.closedOnEitherSide}

	ifKeyword   = singleSchemaKeyword{"if", "if", func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.IfDiff }, nil}
	thenKeyword = singleSchemaKeyword{"then", "then", func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.ThenDiff }, nil}
	elseKeyword = singleSchemaKeyword{"else", "else", func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.ElseDiff }, nil}

	containsKeyword      = singleSchemaKeyword{"contains", "contains", func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.ContainsDiff }, nil}
	contentSchemaKeyword = singleSchemaKeyword{"contentSchema", "content-schema", func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.ContentSchemaDiff }, nil}
)

// singleSchemaKeywordChanges reports each of keywords that was added to or
// removed from the body schema of one media type and from its modified
// properties. The ids are <direction>-<body|property>-<idName>-<added|removed>.
func singleSchemaKeywordChanges(info mediaTypeInfo, direction Direction, keywords ...singleSchemaKeyword) Changes {
	result := bodySingleSchemaKeywordChanges(info, direction, keywords...)

	info.walkProperties(func(p mediaTypePropertyInfo) {
		result = append(result, propertySingleSchemaKeywordChanges(p, direction, keywords...)...)
	})

	return result
}

func bodySingleSchemaKeywordChanges(info mediaTypeInfo, direction Direction, keywords ...singleSchemaKeyword) Changes {
	var args []any
	if direction == DirectionResponse {
		args = []any{info.responseStatus}
	}
	return nodeSingleSchemaKeywordChanges(info, info.schemaDiff, direction, "body", args, info.newChange, keywords)
}

func propertySingleSchemaKeywordChanges(p mediaTypePropertyInfo, direction Direction, keywords ...singleSchemaKeyword) Changes {
	args := []any{p.FullName()}
	if direction == DirectionResponse {
		args = append(args, p.responseStatus)
	}
	return nodeSingleSchemaKeywordChanges(p.mediaTypeInfo, p.propertyDiff, direction, "property", args, p.newChange, keywords)
}

func nodeSingleSchemaKeywordChanges(
	info mediaTypeInfo,
	schemaDiff *diff.SchemaDiff,
	direction Direction,
	scope string,
	args []any,
	newChange newChangeFunc,
	keywords []singleSchemaKeyword,
) Changes {
	result := make(Changes, 0)
	for _, keyword := range keywords {
		keywordDiff := keyword.diff(schemaDiff)
		if keywordDiff == nil {
			continue
		}
		if keyword.reportedElsewhere != nil && keyword.reportedElsewhere(schemaDiff) {
			continue
		}
		baseSource, revisionSource := location.SchemaFieldSources(info.operationsSources, info.operationItem, schemaDiff, keyword.keyword)
		if keywordDiff.SchemaAdded {
			result = append(result, newChange(boundRuleId(direction, scope, keyword.idName, "added"), args, "").
				WithSources(nil, revisionSource))
		}
		if keywordDiff.SchemaDeleted {
			result = append(result, newChange(boundRuleId(direction, scope, keyword.idName, "removed"), args, "").
				WithSources(baseSource, nil))
		}
	}
	return result
}
