package checker

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// A Disclaimer only names the problem. The ceiling it puts on a severity is in
// disclaimerCeilings; its explanation is a localized message.
type Disclaimer = rules.Disclaimer

const DisclaimerAllOfNotFlattened = rules.DisclaimerAllOfNotFlattened

// A disclaimer with no ceiling here leaves the severity alone.
var disclaimerCeilings = map[Disclaimer]Level{
	// Every change under an unflattened allOf is doubtful in the same way, so
	// the ceiling applies to all of them: warning states the doubt, which is
	// what the severity rule reserves warning for.
	DisclaimerAllOfNotFlattened: WARN,
}

// A level the caller set is not lowered.
func capByDisclaimers(config *Config, changes Changes) Changes {
	for i, change := range changes {
		apiChange, ok := change.(ApiChange)
		if !ok || config.overriddenLevels[apiChange.Id] {
			continue
		}
		for _, d := range apiChange.Disclaimers {
			if ceiling := disclaimerCeilings[d]; ceiling != NONE && apiChange.Level > ceiling {
				apiChange.Level = ceiling
			}
		}
		changes[i] = apiChange
	}
	return changes
}

// allOfDisclaimers determines whether a change is under an allOf branch or has an allOf itself, and returns the appropriate disclaimers.
// Two ways underAllOf is true:
//  1. The walk is under an allOf branch, so the change is in a sub-schema that is not flattened.
//  2. The schema itself has an allOf
//
// A change of a rule that is exempt from the disclaimer never gets it. The
// four removed allOf rules are not exempt, so they keep it through the
// schemaHasAllOf test.
func allOfDisclaimers(underAllOf bool, schemaDiff *diff.SchemaDiff, changeID string) []Disclaimer {
	if slices.Contains(ruleById()[changeID].ExemptFrom, DisclaimerAllOfNotFlattened) {
		return nil
	}
	if schemaDiff != nil && (schemaHasAllOf(schemaDiff.Base) || schemaHasAllOf(schemaDiff.Revision)) {
		underAllOf = true
	}
	if !underAllOf {
		return nil
	}
	return []Disclaimer{DisclaimerAllOfNotFlattened}
}

func schemaHasAllOf(schema *openapi3.Schema) bool {
	return schema != nil && len(schema.AllOf) > 0
}
