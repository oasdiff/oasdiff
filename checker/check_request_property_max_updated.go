package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/bound"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyMaxDecreasedId                      = "request-body-max-decreased"
	RequestBodyMaxIncreasedId                      = "request-body-max-increased"
	RequestPropertyMaxDecreasedId                  = "request-property-max-decreased"
	RequestReadOnlyPropertyMaxDecreasedId          = "request-read-only-property-max-decreased"
	RequestPropertyMaxIncreasedId                  = "request-property-max-increased"
	RequestBodyExclusiveMaxDecreasedId             = "request-body-exclusive-max-decreased"
	RequestBodyExclusiveMaxIncreasedId             = "request-body-exclusive-max-increased"
	RequestPropertyExclusiveMaxDecreasedId         = "request-property-exclusive-max-decreased"
	RequestReadOnlyPropertyExclusiveMaxDecreasedId = "request-read-only-property-exclusive-max-decreased"
	RequestPropertyExclusiveMaxIncreasedId         = "request-property-exclusive-max-increased"
)

func RequestPropertyMaxDecreasedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)

	diffwalk.WalkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info diffwalk.MediaTypeInfo) {
		if maxDiff := info.SchemaDiff.MaxDiff; maxDiff != nil &&
			maxDiff.From != nil && maxDiff.To != nil {
			baseSource, revisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "maximum")
			if bound.Decreased(maxDiff) {
				result = append(result, info.NewChange(
					RequestBodyMaxDecreasedId,
					[]any{maxDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			} else {
				result = append(result, info.NewChange(
					RequestBodyMaxIncreasedId,
					[]any{maxDiff.From, maxDiff.To},
					"",
				).WithSources(baseSource, revisionSource))
			}
		}
		if exMaxDiff := info.SchemaDiff.ExclusiveMaxDiff; exMaxDiff != nil &&
			exMaxDiff.From != nil && exMaxDiff.To != nil &&
			(bound.Increased(exMaxDiff) || bound.Decreased(exMaxDiff)) {
			exBaseSource, exRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, info.SchemaDiff, "exclusiveMaximum")
			if bound.Decreased(exMaxDiff) {
				result = append(result, info.NewChange(
					RequestBodyExclusiveMaxDecreasedId,
					[]any{exMaxDiff.To},
					"",
				).WithSources(exBaseSource, exRevisionSource))
			} else {
				result = append(result, info.NewChange(
					RequestBodyExclusiveMaxIncreasedId,
					[]any{exMaxDiff.From, exMaxDiff.To},
					"",
				).WithSources(exBaseSource, exRevisionSource))
			}
		}

		info.WalkProperties(func(p diffwalk.MediaTypePropertyInfo) {
			propName := p.FullName()

			if maxDiff := p.PropertyDiff.MaxDiff; maxDiff != nil &&
				maxDiff.From != nil && maxDiff.To != nil {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "maximum")
				if bound.Decreased(maxDiff) {
					id := RequestPropertyMaxDecreasedId
					if p.PropertyDiff.Revision.ReadOnly {
						id = RequestReadOnlyPropertyMaxDecreasedId
					}
					result = append(result, p.NewChange(
						id,
						[]any{propName, maxDiff.To},
						"",
					).WithSources(propBaseSource, propRevisionSource))
				} else {
					result = append(result, p.NewChange(
						RequestPropertyMaxIncreasedId,
						[]any{propName, maxDiff.From, maxDiff.To},
						"",
					).WithSources(propBaseSource, propRevisionSource))
				}
			}

			if exMaxDiff := p.PropertyDiff.ExclusiveMaxDiff; exMaxDiff != nil &&
				exMaxDiff.From != nil && exMaxDiff.To != nil &&
				(bound.Increased(exMaxDiff) || bound.Decreased(exMaxDiff)) {
				propBaseSource, propRevisionSource := location.SchemaFieldSources(operationsSources, info.OpInfo.Operations, p.PropertyDiff, "exclusiveMaximum")
				if bound.Decreased(exMaxDiff) {
					id := RequestPropertyExclusiveMaxDecreasedId
					if p.PropertyDiff.Revision.ReadOnly {
						id = RequestReadOnlyPropertyExclusiveMaxDecreasedId
					}
					result = append(result, p.NewChange(
						id,
						[]any{propName, exMaxDiff.To},
						"",
					).WithSources(propBaseSource, propRevisionSource))
				} else {
					result = append(result, p.NewChange(
						RequestPropertyExclusiveMaxIncreasedId,
						[]any{propName, exMaxDiff.From, exMaxDiff.To},
						"",
					).WithSources(propBaseSource, propRevisionSource))
				}
			}
		})
	})

	return result
}
