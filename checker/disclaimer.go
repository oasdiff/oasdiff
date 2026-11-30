package checker

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
)

// A Disclaimer says why oasdiff could not compare something exactly. When one
// applies, the rule's severity may be too strong for the change it describes.
//
// A Disclaimer only names the problem. The ceiling it puts on a severity is in
// disclaimerCeilings; its explanation is a localized message.
type Disclaimer int

const (
	// DisclaimerAllOfNotFlattened marks a change found inside an allOf branch
	// that was compared branch by branch. A sibling branch may already describe
	// what changed here, so the change may have no effect on the merged schema.
	DisclaimerAllOfNotFlattened Disclaimer = iota + 1
)

func (d Disclaimer) String() string {
	switch d {
	case DisclaimerAllOfNotFlattened:
		return "all-of-not-flattened"
	}
	return "unknown-disclaimer"
}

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
// Changes whose ID is in allOfDisclaimerSkipIds never get a disclaimer. The
// four removed allOf ids are not in the map, so they keep it through the
// schemaHasAllOf test.
func allOfDisclaimers(underAllOf bool, schemaDiff *diff.SchemaDiff, changeID string) []Disclaimer {
	if allOfDisclaimerSkipIds[changeID] {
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

// allOfDisclaimerSkipIds are the allOf branch changes that never carry
// DisclaimerAllOfNotFlattened. The disclaimer says a sibling branch may still
// guarantee what this branch dropped, which only holds when a constraining
// branch is removed: an added branch drops nothing, and an annotation-only
// branch never constrained anything.
var allOfDisclaimerSkipIds = map[string]bool{
	RequestBodyAllOfAddedId:                      true,
	RequestPropertyAllOfAddedId:                  true,
	ResponseBodyAllOfAddedId:                     true,
	ResponsePropertyAllOfAddedId:                 true,
	RequestBodyAllOfAddedAnnotationOnlyId:        true,
	RequestBodyAllOfRemovedAnnotationOnlyId:      true,
	RequestPropertyAllOfAddedAnnotationOnlyId:    true,
	RequestPropertyAllOfRemovedAnnotationOnlyId:  true,
	ResponseBodyAllOfAddedAnnotationOnlyId:       true,
	ResponseBodyAllOfRemovedAnnotationOnlyId:     true,
	ResponsePropertyAllOfAddedAnnotationOnlyId:   true,
	ResponsePropertyAllOfRemovedAnnotationOnlyId: true,
}

func schemaHasAllOf(schema *openapi3.Schema) bool {
	return schema != nil && len(schema.AllOf) > 0
}
