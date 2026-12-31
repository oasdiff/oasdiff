package object

import (
	"regexp"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/rules"
)

// UndeclaredPropertyDecision is whether an object schema rejects an undeclared
// property name as an additional property.
type UndeclaredPropertyDecision int

const (
	// UndeclaredPropertyAdmitted means the object admits the name:
	// additionalProperties is not false, or a patternProperties pattern matched
	// the name.
	UndeclaredPropertyAdmitted UndeclaredPropertyDecision = iota
	// UndeclaredPropertyRejected means additionalProperties is false and every
	// patternProperties pattern compiled and did not match the name.
	UndeclaredPropertyRejected
	// UndeclaredPropertyUncertain means additionalProperties is false, no
	// compilable patternProperties pattern matched the name, and at least one
	// pattern could not be compiled by Go's regular expression engine.
	UndeclaredPropertyUncertain
)

// CheckUndeclaredProperty reports whether schema rejects a key called name
// that its properties do not declare: additionalProperties is false and no
// pattern of patternProperties matches the name. additionalProperties applies
// only to the names that neither properties nor patternProperties cover.
//
// JSON Schema patterns are ECMA 262 and Go's regexp engine is RE2. A pattern
// that does not compile in Go may still match name, so if no compilable
// pattern matches name and at least one pattern fails to compile, the result
// is UndeclaredPropertyUncertain.
func CheckUndeclaredProperty(schema *openapi3.Schema, name string) UndeclaredPropertyDecision {
	if AdditionalProperties.Mode(schema) != ExtraKeysNone {
		return UndeclaredPropertyAdmitted
	}
	hasUncompilable := false
	for pattern := range schema.PatternProperties {
		matched, err := regexp.MatchString(pattern, name)
		if err != nil {
			hasUncompilable = true
			continue
		}
		if matched {
			return UndeclaredPropertyAdmitted
		}
	}
	if hasUncompilable {
		return UndeclaredPropertyUncertain
	}
	return UndeclaredPropertyRejected
}

// CheckRejectedAsAdditional reports whether an object with
// additionalProperties: false rejects a property that was removed from it or
// added to it, on the given side of the wire.
//
// A request is validated by the server, with the revision: one that still
// sends a removed property is rejected if the revision does not admit the
// name. A response is validated by a client built on the base: one with an
// added property is rejected if the base did not admit the name.
func CheckRejectedAsAdditional(direction rules.Direction, property schemawalk.Property) UndeclaredPropertyDecision {
	if property.Parent == nil {
		return UndeclaredPropertyAdmitted
	}
	switch direction {
	case rules.DirectionRequest:
		return CheckUndeclaredProperty(property.Parent.Revision, property.Name)
	case rules.DirectionResponse:
		return CheckUndeclaredProperty(property.Parent.Base, property.Name)
	}
	return UndeclaredPropertyAdmitted
}
