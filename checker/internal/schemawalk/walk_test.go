package schemawalk_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// notTraversed are SchemaDiff fields that hold a sub-schema comparison the walk
// deliberately does not descend into, with the reason. A field that is neither
// walked nor listed here fails the test below.
var notTraversed = map[string]string{
	"DefsDiff": "$defs is a namespace of schemas reached through $ref, so a change to one is reported where it is used; walking it as well would report the change twice",
}

// A sub-schema field added to SchemaDiff has to be added to the walk, or
// every check built on the walk silently stops seeing changes under it. That is
// a quiet failure: the checks keep passing, on less of the document.
//
// Each field is filled on its own and the walk is run over it, so what fails is
// a sub-schema the walk never reaches.
func TestSubschemaTraversalIsComplete(t *testing.T) {
	for _, name := range subschemaFields() {
		t.Run(name, func(t *testing.T) {
			target := &diff.SchemaDiff{}
			root := &diff.SchemaDiff{}
			putSubschema(t, root, name, target)

			reached := false
			schemawalk.ModifiedProperties(root, func(_ schemawalk.Property, schemaDiff *diff.SchemaDiff) {
				if schemaDiff == target {
					reached = true
				}
			})

			if reason, ok := notTraversed[name]; ok {
				require.Falsef(t, reached,
					"SchemaDiff.%s is listed in notTraversed but the walk descends into it\n  reason given: %s", name, reason)
				return
			}
			require.Truef(t, reached,
				"the walk does not descend into SchemaDiff.%s\n"+
					"  every check built on the walk will miss changes under it\n"+
					"  add it to the walk, or to notTraversed with a reason", name)
		})
	}
}

// Two properties at every level share the same child. A path-by-path walk
// would invoke the callback 2^20 times for this small acyclic graph.
func TestSubschemaWalkSharedDiamondVisitsEachContextOnce(t *testing.T) {
	const depth = 20
	child := &diff.SchemaDiff{}
	for range depth {
		child = &diff.SchemaDiff{
			PropertiesDiff: &diff.SchemasDiff{
				Modified: diff.ModifiedSchemasMap{
					"left":  child,
					"right": child,
				},
			},
		}
	}

	visits := 0
	schemawalk.ModifiedProperties(child, func(_ schemawalk.Property, _ *diff.SchemaDiff) {
		visits++
	})
	require.Equal(t, depth, visits)
}

// putSubschema sets the named SchemaDiff field to a value holding target, in
// whichever shape that field uses to carry sub-schemas.
func putSubschema(t *testing.T, schemaDiff *diff.SchemaDiff, field string, target *diff.SchemaDiff) {
	t.Helper()

	f := reflect.ValueOf(schemaDiff).Elem().FieldByName(field)
	require.Truef(t, f.IsValid(), "SchemaDiff has no field %s", field)

	switch f.Type() {
	case reflect.TypeFor[*diff.SchemaDiff]():
		f.Set(reflect.ValueOf(target))
	case reflect.TypeFor[*diff.SubschemasDiff]():
		f.Set(reflect.ValueOf(&diff.SubschemasDiff{Modified: diff.ModifiedSubschemas{{Diff: target}}}))
	case reflect.TypeFor[*diff.SchemasDiff]():
		f.Set(reflect.ValueOf(&diff.SchemasDiff{Modified: diff.ModifiedSchemasMap{"subschema": target}}))
	default:
		require.Failf(t, "unknown sub-schema shape",
			"SchemaDiff.%s is a %s, which this test cannot fill\n"+
				"  teach putSubschema to build one, so the walk is checked against it too", field, f.Type())
	}
}

// subschemaFields returns the SchemaDiff fields that hold a comparison of one or
// more sub-schemas, which are the ones a traversal has to descend into.
func subschemaFields() []string {
	var names []string
	for f := range reflect.TypeFor[diff.SchemaDiff]().Fields() {
		if !f.IsExported() || !strings.HasSuffix(f.Name, "Diff") {
			continue
		}
		if holdsSubschemas(f.Type, map[reflect.Type]bool{}) {
			names = append(names, f.Name)
		}
	}
	return names
}

// holdsSubschemas reports whether a type is, or contains, a SchemaDiff. seen
// stops the recursion on the cycles SchemaDiff's own fields form.
func holdsSubschemas(t reflect.Type, seen map[reflect.Type]bool) bool {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Map {
		t = t.Elem()
	}
	if t == reflect.TypeFor[diff.SchemaDiff]() {
		return true
	}
	if t.Kind() != reflect.Struct || seen[t] {
		return false
	}
	seen[t] = true
	for f := range t.Fields() {
		if holdsSubschemas(f.Type, seen) {
			return true
		}
	}
	return false
}

func modifiedProperties(properties map[string]*diff.SchemaDiff) *diff.SchemasDiff {
	return &diff.SchemasDiff{Modified: properties}
}

// A schema is negated under an odd number of `not` keywords.
func TestNegated(t *testing.T) {
	root := &diff.SchemaDiff{
		PropertiesDiff: modifiedProperties(map[string]*diff.SchemaDiff{
			"a": {
				NotDiff: &diff.SchemaDiff{
					PropertiesDiff: modifiedProperties(map[string]*diff.SchemaDiff{
						"b": {NotDiff: &diff.SchemaDiff{}},
					}),
				},
			},
		}),
	}

	negated := map[string]bool{}
	schemawalk.ModifiedProperties(root, func(property schemawalk.Property, _ *diff.SchemaDiff) {
		negated[schemawalk.PropertyFullName(property.Path, property.Name)] = property.Negated
	})
	require.Equal(t, map[string]bool{
		"a":           false,
		"a/not":       true,
		"a/not/b":     true,
		"a/not/b/not": false,
	}, negated)
}

// A property named "not" has the path of the `not` keyword beside it, and
// only the keyword negates.
func TestNegated_PropertyNamedNot(t *testing.T) {
	property := &diff.SchemaDiff{}
	keyword := &diff.SchemaDiff{}
	root := &diff.SchemaDiff{
		PropertiesDiff: modifiedProperties(map[string]*diff.SchemaDiff{
			"a": {
				NotDiff:        keyword,
				PropertiesDiff: modifiedProperties(map[string]*diff.SchemaDiff{"not": property}),
			},
		}),
	}

	negated := map[*diff.SchemaDiff]bool{}
	schemawalk.ModifiedProperties(root, func(p schemawalk.Property, schemaDiff *diff.SchemaDiff) {
		if schemaDiff == keyword || schemaDiff == property {
			require.Equal(t, "a/not", schemawalk.PropertyFullName(p.Path, p.Name))
		}
		negated[schemaDiff] = p.Negated
	})
	require.True(t, negated[keyword])
	require.False(t, negated[property])
}
