package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMinIncreasedId                      = "request-body-min-increased"
	RequestBodyMinDecreasedId                      = "request-body-min-decreased"
	RequestPropertyMinIncreasedId                  = "request-property-min-increased"
	RequestReadOnlyPropertyMinIncreasedId          = "request-read-only-property-min-increased"
	RequestPropertyMinDecreasedId                  = "request-property-min-decreased"
	RequestBodyExclusiveMinIncreasedId             = "request-body-exclusive-min-increased"
	RequestBodyExclusiveMinDecreasedId             = "request-body-exclusive-min-decreased"
	RequestPropertyExclusiveMinIncreasedId         = "request-property-exclusive-min-increased"
	RequestReadOnlyPropertyExclusiveMinIncreasedId = "request-read-only-property-exclusive-min-increased"
	RequestPropertyExclusiveMinDecreasedId         = "request-property-exclusive-min-decreased"
)

func RequestPropertyMinIncreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if minDiff := info.SchemaDiff.MinDiff; minDiff != nil &&
			minDiff.From != nil && minDiff.To != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.MethodDiff, info.SchemaDiff, "minimum")
			if isIncreasedValue(minDiff) {
				result = append(result, info.NewChange(
					RequestBodyMinIncreasedId,
					[]any{minDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			} else {
				result = append(result, info.NewChange(
					RequestBodyMinDecreasedId,
					[]any{minDiff.From, minDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}
		if exMinDiff := info.SchemaDiff.ExclusiveMinDiff; exMinDiff != nil &&
			exMinDiff.From != nil && exMinDiff.To != nil &&
			(isIncreasedValue(exMinDiff) || isDecreasedValue(exMinDiff)) {
			exBaseSource, exRevisionSource := location.SchemaFieldSources(operationsSources, info.MethodDiff, info.SchemaDiff, "exclusiveMinimum")
			if isIncreasedValue(exMinDiff) {
				result = append(result, info.NewChange(
					RequestBodyExclusiveMinIncreasedId,
					[]any{exMinDiff.To},
					"",
				).WithSources(exBaseSource, exRevisionSource))
			} else {
				result = append(result, info.NewChange(
					RequestBodyExclusiveMinDecreasedId,
					[]any{exMinDiff.From, exMinDiff.To},
					"",
				).WithSources(exBaseSource, exRevisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			if minDiff := p.PropertyDiff.MinDiff; minDiff != nil &&
				minDiff.From != nil && minDiff.To != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.MethodDiff, p.PropertyDiff, "minimum")
				if isIncreasedValue(minDiff) {
					id := RequestPropertyMinIncreasedId
					if p.PropertyDiff.Revision.ReadOnly {
						id = RequestReadOnlyPropertyMinIncreasedId
					}
					result = append(result, p.NewChange(
						id,
						[]any{propName, minDiff.To},
						"",
					).WithSources(propBaseSource, propRevisionSource))
				} else {
					result = append(result, p.NewChange(
						RequestPropertyMinDecreasedId,
						[]any{propName, minDiff.From, minDiff.To},
						"",
					).WithSources(propBaseSource, propRevisionSource))
				}
			}

			if exMinDiff := p.PropertyDiff.ExclusiveMinDiff; exMinDiff != nil &&
				exMinDiff.From != nil && exMinDiff.To != nil &&
				(isIncreasedValue(exMinDiff) || isDecreasedValue(exMinDiff)) {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.MethodDiff, p.PropertyDiff, "exclusiveMinimum")
				if isIncreasedValue(exMinDiff) {
					id := RequestPropertyExclusiveMinIncreasedId
					if p.PropertyDiff.Revision.ReadOnly {
						id = RequestReadOnlyPropertyExclusiveMinIncreasedId
					}
					result = append(result, p.NewChange(
						id,
						[]any{propName, exMinDiff.To},
						"",
					).WithSources(propBaseSource, propRevisionSource))
				} else {
					result = append(result, p.NewChange(
						RequestPropertyExclusiveMinDecreasedId,
						[]any{propName, exMinDiff.From, exMinDiff.To},
						"",
					).WithSources(propBaseSource, propRevisionSource))
				}
			}
		})
	})

	return result
}
