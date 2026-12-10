package checker

import (
	"math"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/metaschema"
	"github.com/oasdiff/oasdiff/diff"
)

// openUnionAccepted reports whether every base union around an enum already
// accepted value through another of its anyOf branches, as it does for
// `anyOf: [{enum: [a, b]}, {type: string}]`. A client written against that
// contract already handles any string, so adding the value to the enum does
// not widen what the response can carry.
//
// oneOf is left out: a value that matches two branches is invalid there, so an
// enum that grows into its sibling's values narrows the union. The walk
// reports a shared enum schema once, for every place it is at, so it counts
// as accepted only when every reference to it is such a branch.
func (p mediaTypePropertyInfo) openUnionAccepted(value any, references func() schemawalk.References) bool {
	if p.Name != "" {
		return false
	}
	parents, shared := references().Parents(p.FullName())
	if !shared {
		parents = []*diff.SchemaDiff{p.Parent}
	}
	return !slices.ContainsFunc(parents, func(parent *diff.SchemaDiff) bool {
		return !anyOfSiblingAccepts(parent, p.propertyDiff, value)
	})
}

// anyOfSiblingAccepts reports whether branch is an anyOf branch of union and
// union's base already accepted value through any of its branches. The
// branch itself never qualifies: it has an enum keyword.
func anyOfSiblingAccepts(union *diff.SchemaDiff, branch *diff.SchemaDiff, value any) bool {
	if union == nil || union.AnyOfDiff == nil || union.Base == nil {
		return false
	}
	if !slices.ContainsFunc(union.AnyOfDiff.Modified, func(m *diff.ModifiedSubschema) bool { return m.Diff == branch }) {
		return false
	}
	return slices.ContainsFunc(union.Base.AnyOf, func(sibling *openapi3.SchemaRef) bool {
		return sibling != nil && acceptsEveryValueOfType(sibling.Value, value)
	})
}

// nonNarrowingKeywords are the schema keywords, other than annotations and
// extensions, that do not narrow the set of accepted values: default and
// deprecated describe the value, readOnly says where it appears, nullable
// adds null, and $comment is a comment.
var nonNarrowingKeywords = map[string]bool{
	"default": true, "deprecated": true, "readOnly": true, "nullable": true, "$comment": true,
}

// narrows reports whether a schema keyword may narrow the set of accepted
// values. An unfamiliar keyword is taken to narrow.
func narrows(keyword string) bool {
	return !metaschema.IsAnnotation(keyword) && !nonNarrowingKeywords[keyword] && !strings.HasPrefix(keyword, "x-")
}

// acceptsEveryValueOfType reports whether schema accepts any value of value's
// JSON type. Only a schema whose one keyword that narrows is type qualifies.
func acceptsEveryValueOfType(schema *openapi3.Schema, value any) bool {
	if schema == nil {
		return false
	}
	if schema.Always != nil {
		return *schema.Always
	}
	fields, err := schema.MarshalYAML()
	if err != nil {
		return false
	}
	keywords, ok := fields.(map[string]any)
	if !ok {
		return false
	}
	for keyword := range keywords {
		if keyword != "type" && narrows(keyword) {
			return false
		}
	}
	return slices.ContainsFunc(jsonTypes(value), schema.Type.Permits)
}

// jsonTypes returns the JSON Schema types that value is an instance of.
func jsonTypes(value any) []string {
	switch v := value.(type) {
	case string:
		return []string{"string"}
	case bool:
		return []string{"boolean"}
	case nil:
		return []string{"null"}
	case float64:
		if v == math.Trunc(v) {
			return []string{"number", "integer"}
		}
		return []string{"number"}
	case int, int64:
		return []string{"number", "integer"}
	}
	return nil
}
