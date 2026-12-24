package values

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
)

// BecameNotEnum reports whether the schema now accepts every value of its type,
// not only whether the enum keyword was dropped: EnumDeleted alone is also true
// when the enum moved into a subschema, which can narrow the values. Removing
// only some values is not this change.
func BecameNotEnum(schemaDiff *diff.SchemaDiff) bool {
	return schemaDiff.EnumDiff != nil && schemaDiff.EnumDiff.EnumDeleted && !mayRestrictValues(schemaDiff.Revision)
}

// BecameEnum is the mirror of BecameNotEnum: the enum keyword appeared on a
// schema that had nothing else restricting its values.
func BecameEnum(schemaDiff *diff.SchemaDiff) bool {
	return schemaDiff.EnumDiff != nil && schemaDiff.EnumDiff.EnumAdded && !mayRestrictValues(schemaDiff.Base)
}

// mayRestrictValues reports whether a schema has keywords that can limit its
// values the way an enum does. When it does, the enum may have moved rather
// than gone (for example into a oneOf branch), so a dropped enum cannot be
// proven to widen.
func mayRestrictValues(schema *openapi3.Schema) bool {
	return schema != nil && (len(schema.OneOf) > 0 || len(schema.AnyOf) > 0 || len(schema.AllOf) > 0 ||
		schema.Not != nil || schema.Const != nil || schema.If != nil || schema.Then != nil || schema.Else != nil)
}

// DeletedEnumValues returns the values removed from an enum, or none when the
// enum itself was removed, since the values are then still accepted.
func DeletedEnumValues(schemaDiff *diff.SchemaDiff) diff.EnumValues {
	if schemaDiff.EnumDiff == nil || BecameNotEnum(schemaDiff) {
		return nil
	}
	return schemaDiff.EnumDiff.Deleted
}

// AddedEnumValues returns the values added to an enum, or none when the enum
// itself was added, since the schema is then narrowed to them, not widened by them.
func AddedEnumValues(schemaDiff *diff.SchemaDiff) diff.EnumValues {
	if schemaDiff.EnumDiff == nil || BecameEnum(schemaDiff) {
		return nil
	}
	return schemaDiff.EnumDiff.Added
}
