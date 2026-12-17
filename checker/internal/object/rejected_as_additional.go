package object

import (
	"regexp"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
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
	return !matchesPatternProperty(schema, name)
}

func matchesPatternProperty(schema *openapi3.Schema, name string) bool {
	for pattern := range schema.PatternProperties {
		if matched, err := regexp.MatchString(pattern, name); err == nil && matched {
			return true
		}
	}
	return false
}

// RejectsUnevaluatedProperty reports whether schema rejects a key called name
// through unevaluatedProperties: false. unevaluatedProperties applies only to
// keys that neither schema nor any subschema it applies in place (allOf, anyOf,
// oneOf, if/then/else, dependentSchemas) evaluates through properties,
// patternProperties, additionalProperties or an inner unevaluatedProperties.
func RejectsUnevaluatedProperty(schema *openapi3.Schema, name string) bool {
	if UnevaluatedProperties.Mode(schema) != ExtraKeysNone {
		return false
	}
	return !evaluatesProperty(schema, name, map[*openapi3.Schema]bool{})
}

func evaluatesProperty(schema *openapi3.Schema, name string, visiting map[*openapi3.Schema]bool) bool {
	if schema == nil || visiting[schema] {
		return false
	}
	visiting[schema] = true
	if _, ok := schema.Properties[name]; ok {
		return true
	}
	if matchesPatternProperty(schema, name) {
		return true
	}
	if admitsExtraKeys(schema.AdditionalProperties) || admitsExtraKeys(schema.UnevaluatedProperties) {
		return true
	}
	for _, refs := range []openapi3.SchemaRefs{schema.AllOf, schema.AnyOf, schema.OneOf} {
		for _, ref := range refs {
			if ref != nil && evaluatesProperty(ref.Value, name, visiting) {
				return true
			}
		}
	}
	for _, ref := range []*openapi3.SchemaRef{schema.If, schema.Then, schema.Else} {
		if ref != nil && evaluatesProperty(ref.Value, name, visiting) {
			return true
		}
	}
	for _, ref := range schema.DependentSchemas {
		if ref != nil && evaluatesProperty(ref.Value, name, visiting) {
			return true
		}
	}
	return false
}

func admitsExtraKeys(bs openapi3.BoolSchema) bool {
	return bs.Schema != nil || (bs.Has != nil && *bs.Has)
}

func schemaForDirection(direction rules.Direction, schemaDiff *diff.SchemaDiff) *openapi3.Schema {
	if schemaDiff == nil {
		return nil
	}
	switch direction {
	case rules.DirectionRequest:
		return schemaDiff.Revision
	case rules.DirectionResponse:
		return schemaDiff.Base
	}
	return nil
}

// ExtraPropertyRejection names the keyword that rejects an added or removed
// property as an extra key, or NotRejected when the object admits it.
type ExtraPropertyRejection int

const (
	NotRejected ExtraPropertyRejection = iota
	RejectedByAdditionalProperties
	RejectedByUnevaluatedProperties
)

// RejectedAsAdditional reports whether an object rejects a property that was
// removed from it or added to it, on the given side of the wire, and names the
// keyword that rejects it.
//
// A request is validated by the server, with the revision: one that still
// sends a removed property is rejected if the revision does not admit the
// name. A response is validated by a client built on the base: one with an
// added property is rejected if the base did not admit the name.
//
// unevaluatedProperties: false also closes schemas applied in place through
// allOf, anyOf, oneOf, if/then/else or dependentSchemas, so enclosing schemas
// are checked too.
func RejectedAsAdditional(direction rules.Direction, referrers func() schemawalk.Referrers, property schemawalk.Property) ExtraPropertyRejection {
	if property.Parent == nil {
		return NotRejected
	}
	if RejectsUndeclaredProperty(schemaForDirection(direction, property.Parent), property.Name) {
		return RejectedByAdditionalProperties
	}
	if RejectsUnevaluatedProperty(schemaForDirection(direction, property.Parent), property.Name) {
		return RejectedByUnevaluatedProperties
	}
	for _, enclosing := range referrers().Enclosing(property.Parent) {
		if enclosing == property.Parent {
			continue
		}
		if RejectsUnevaluatedProperty(schemaForDirection(direction, enclosing), property.Name) {
			return RejectedByUnevaluatedProperties
		}
	}
	return NotRejected
}
