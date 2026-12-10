package object

import (
	"regexp"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/rules"
)

// RejectsUndeclaredProperty reports whether schema rejects a key called name
// that its properties do not declare: additionalProperties is false and no
// pattern of patternProperties matches the name. additionalProperties applies
// only to the names that neither properties nor patternProperties cover.
//
// A pattern that does not compile is taken not to match: the patterns are
// ECMA 262 and Go's are RE2, and a name is only known to be admitted when a
// pattern is seen to match it.
func RejectsUndeclaredProperty(schema *openapi3.Schema, name string) bool {
	if AdditionalProperties.Mode(schema) != ExtraKeysNone {
		return false
	}
	for pattern := range schema.PatternProperties {
		if matched, err := regexp.MatchString(pattern, name); err == nil && matched {
			return false
		}
	}
	return true
}

// RejectedAsAdditional reports whether an object with additionalProperties:
// false rejects a property that was removed from it or added to it, on the
// given side of the wire.
//
// A request is validated by the server, with the revision: one that still
// sends a removed property is rejected if the revision does not admit the
// name. A response is validated by a client built on the base: one with an
// added property is rejected if the base did not admit the name.
func RejectedAsAdditional(direction rules.Direction, property schemawalk.Property) bool {
	if property.Parent == nil {
		return false
	}
	switch direction {
	case rules.DirectionRequest:
		return RejectsUndeclaredProperty(property.Parent.Revision, property.Name)
	case rules.DirectionResponse:
		return RejectsUndeclaredProperty(property.Parent.Base, property.Name)
	}
	return false
}
