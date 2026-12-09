package checker

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

// extraKeysKeyword is a keyword that says which keys an object admits beyond
// the ones it declares: additionalProperties or unevaluatedProperties. Its
// value is true, false or a subschema.
type extraKeysKeyword struct {
	name string // as written in a schema
	// value reads the keyword from a schema.
	value func(*openapi3.Schema) openapi3.BoolSchema
	// allowedDiff is the change of the keyword between absent, true and false.
	allowedDiff func(*diff.SchemaDiff) *diff.ValueDiff
	// subschemaDiff is the change of the keyword's subschema.
	subschemaDiff func(*diff.SchemaDiff) *diff.SchemaDiff
	// closingOnly limits the keyword to the changes that have false on either
	// side. The rules for a subschema that was added or removed report the
	// others.
	closingOnly bool
}

var (
	extraKeysAdditionalProperties = extraKeysKeyword{
		name:          "additionalProperties",
		value:         func(s *openapi3.Schema) openapi3.BoolSchema { return s.AdditionalProperties },
		allowedDiff:   func(d *diff.SchemaDiff) *diff.ValueDiff { return d.AdditionalPropertiesAllowedDiff },
		subschemaDiff: func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.AdditionalPropertiesDiff },
	}

	extraKeysUnevaluatedProperties = extraKeysKeyword{
		name:          "unevaluatedProperties",
		value:         func(s *openapi3.Schema) openapi3.BoolSchema { return s.UnevaluatedProperties },
		allowedDiff:   func(d *diff.SchemaDiff) *diff.ValueDiff { return d.UnevaluatedPropertiesAllowedDiff },
		subschemaDiff: func(d *diff.SchemaDiff) *diff.SchemaDiff { return d.UnevaluatedPropertiesDiff },
		closingOnly:   true,
	}
)

// mode returns the form the keyword has in schema.
func (k extraKeysKeyword) mode(schema *openapi3.Schema) additionalPropertiesMode {
	if schema == nil {
		return additionalPropertiesAny
	}
	value := k.value(schema)
	if value.Schema != nil {
		return additionalPropertiesSchema
	}
	if value.Has != nil && !*value.Has {
		return additionalPropertiesNone
	}
	return additionalPropertiesAny
}

// closedOnEitherSide reports whether the keyword is false in the base or in
// the revision.
func (k extraKeysKeyword) closedOnEitherSide(schemaDiff *diff.SchemaDiff) bool {
	return schemaDiff != nil &&
		(k.mode(schemaDiff.Base) == additionalPropertiesNone ||
			k.mode(schemaDiff.Revision) == additionalPropertiesNone)
}

// change reports whether the set of extra keys an object admits shrank
// (narrowed) or grew (widened). Edits inside an existing subschema are left
// to the subschema traversal.
func (k extraKeysKeyword) change(schemaDiff *diff.SchemaDiff) (from, to additionalPropertiesMode, narrowed, widened bool) {
	if schemaDiff == nil {
		return
	}
	subschemaDiff := k.subschemaDiff(schemaDiff)
	subschemaSetOrUnset := subschemaDiff != nil && (subschemaDiff.SchemaAdded || subschemaDiff.SchemaDeleted)
	if k.allowedDiff(schemaDiff) == nil && !subschemaSetOrUnset {
		return
	}
	from = k.mode(schemaDiff.Base)
	to = k.mode(schemaDiff.Revision)
	if k.closingOnly && !k.closedOnEitherSide(schemaDiff) {
		return from, to, false, false
	}
	return from, to, to > from, to < from
}

// changes reports the body that info describes, and each of its properties,
// if the keyword admits fewer extra keys than before (narrowed) or more
// (widened). The message arguments are the two forms, after the property's
// name for a property, followed by statusArgs: the status of a response, and
// nothing for a request.
func (k extraKeysKeyword) changes(info mediaTypeInfo, ids extraKeysIds, statusArgs ...any) Changes {
	var result Changes

	if from, to, narrowed, widened := k.change(info.schemaDiff); narrowed || widened {
		id := ids.bodyWidened
		if narrowed {
			id = ids.bodyNarrowed
		}
		baseSource, revisionSource := location.SchemaFieldSources(info.operationsSources, info.operationItem, info.schemaDiff, k.name)
		args := append([]any{from.String(), to.String()}, statusArgs...)
		result = append(result, info.newChange(id, args, "").WithSources(baseSource, revisionSource))
	}

	info.walkProperties(func(p mediaTypePropertyInfo) {
		from, to, narrowed, widened := k.change(p.propertyDiff)
		if !narrowed && !widened {
			return
		}
		id := ids.propertyWidened
		if narrowed {
			id = ids.propertyNarrowed
		}
		baseSource, revisionSource := location.SchemaFieldSources(info.operationsSources, info.operationItem, p.propertyDiff, k.name)
		args := append([]any{p.FullName(), from.String(), to.String()}, statusArgs...)
		result = append(result, p.newChange(id, args, "").WithSources(baseSource, revisionSource))
	})

	return result
}
