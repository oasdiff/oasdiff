package object_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/object"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

func closedSchema(patterns ...string) *openapi3.Schema {
	s := &openapi3.Schema{
		AdditionalProperties: openapi3.BoolSchema{Has: new(false)},
	}
	if len(patterns) > 0 {
		s.PatternProperties = make(map[string]*openapi3.SchemaRef, len(patterns))
		for _, p := range patterns {
			s.PatternProperties[p] = openapi3.NewSchemaRef("", openapi3.NewSchema())
		}
	}
	return s
}

func TestCheckUndeclaredProperty(t *testing.T) {
	t.Run("open object admits any name", func(t *testing.T) {
		require.Equal(t, object.UndeclaredPropertyAdmitted, object.CheckUndeclaredProperty(nil, "a"))
		require.Equal(t, object.UndeclaredPropertyAdmitted, object.CheckUndeclaredProperty(&openapi3.Schema{}, "a"))
		require.Equal(t, object.UndeclaredPropertyAdmitted, object.CheckUndeclaredProperty(&openapi3.Schema{
			AdditionalProperties: openapi3.BoolSchema{Has: new(true)},
		}, "a"))
		require.Equal(t, object.UndeclaredPropertyAdmitted, object.CheckUndeclaredProperty(&openapi3.Schema{
			AdditionalProperties: openapi3.BoolSchema{Schema: openapi3.NewSchemaRef("", openapi3.NewStringSchema())},
		}, "a"))
	})

	t.Run("closed object without patternProperties rejects", func(t *testing.T) {
		require.Equal(t, object.UndeclaredPropertyRejected, object.CheckUndeclaredProperty(closedSchema(), "a"))
	})

	t.Run("compilable patterns admit matching and reject non-matching", func(t *testing.T) {
		s := closedSchema("^x-", "^meta_")
		require.Equal(t, object.UndeclaredPropertyAdmitted, object.CheckUndeclaredProperty(s, "x-trace"))
		require.Equal(t, object.UndeclaredPropertyAdmitted, object.CheckUndeclaredProperty(s, "meta_id"))
		require.Equal(t, object.UndeclaredPropertyRejected, object.CheckUndeclaredProperty(s, "other"))
	})

	t.Run("uncompilable pattern makes unmatched names uncertain", func(t *testing.T) {
		s := closedSchema("^(?!y)")
		require.Equal(t, object.UndeclaredPropertyUncertain, object.CheckUndeclaredProperty(s, "b"))
	})

	t.Run("matching compilable pattern wins over sibling uncompilable pattern regardless of map order", func(t *testing.T) {
		s := closedSchema("^(?!y)", "(?<=a)b", "^x-")
		for range 50 {
			require.Equal(t, object.UndeclaredPropertyAdmitted, object.CheckUndeclaredProperty(s, "x-trace"))
			require.Equal(t, object.UndeclaredPropertyUncertain, object.CheckUndeclaredProperty(s, "b"))
		}
	})
}

func TestCheckRejectedAsAdditional(t *testing.T) {
	reqParent := &diff.SchemaDiff{
		Base:     &openapi3.Schema{},
		Revision: closedSchema("^(?!y)"),
	}
	respParent := &diff.SchemaDiff{
		Base:     closedSchema("^(?!y)"),
		Revision: &openapi3.Schema{},
	}

	require.Equal(t, object.UndeclaredPropertyAdmitted, object.CheckRejectedAsAdditional(rules.DirectionRequest, schemawalk.Property{Name: "b"}))
	require.Equal(t, object.UndeclaredPropertyUncertain, object.CheckRejectedAsAdditional(rules.DirectionRequest, schemawalk.Property{Name: "b", Parent: reqParent}))
	require.Equal(t, object.UndeclaredPropertyAdmitted, object.CheckRejectedAsAdditional(rules.DirectionResponse, schemawalk.Property{Name: "b", Parent: reqParent}))
	require.Equal(t, object.UndeclaredPropertyUncertain, object.CheckRejectedAsAdditional(rules.DirectionResponse, schemawalk.Property{Name: "b", Parent: respParent}))
	require.Equal(t, object.UndeclaredPropertyAdmitted, object.CheckRejectedAsAdditional(rules.DirectionNone, schemawalk.Property{Name: "b", Parent: reqParent}))
}

func TestPatternMatchesAllNames(t *testing.T) {
	matchesAll := []string{
		"",
		".*",
		".*?",
		"^.*",
		".*$",
		"^",
		"$",
		"a*",
		"a?",
		"a{0,3}",
		"a{0,}",
		"a{0}",
		"^a*",
		"a*$",
		"(.*)",
		"(?:.*)",
		"^.*|foo",
		"foo|",
		"^|foo",
		`^[\s\S]*$`,
		`^[\d\D]*$`,
		`^[\w\W]*$`,
		`^(?:\s|\S)*$`,
		`^([\s\S]*)$`,
		`^(?:[\s\S])*$`,
		`^[\s\S]{0,}$`,
		`^a?[\s\S]*b?$`,
		`^(?:[^\n]|\n)*$`,
		`^(?:[\s\S]*|foo)$`,
		"^(?:.|[\r\n\u2028\u2029])*$",
		`\s*`,
		`\S*`,
	}
	for _, pattern := range matchesAll {
		t.Run("matches/"+pattern, func(t *testing.T) {
			require.True(t, object.PatternMatchesAllNames(pattern), "expected %q to match all names", pattern)
		})
	}

	doesNotMatchAll := []string{
		"^.*$",
		".+",
		"^$",
		"^a*$",
		"^a",
		"a$",
		"foo",
		"^x-",
		`^[\s\S]+$`,
		`^[^\r\n]*$`,
		"$^",
		`$[\s\S]*^`,
		`^[\s\S]*a$`,
		`\b`,
		`\B`,
		`^(.|\n)*$`,
		`^[\S\t\n\f\r ]*$`,
		`^(?:\S|[\t\n\f\r ])*$`,
		`^(?:[^\s]|[\t\n\f\r ])*$`,
		`^[\S\t\n\f\r ]*\s?$`,
		`^[^\s\S]*$`,
		`^[\x00-\s]*$`,
		"^[\x00-\U0010ffff]*$",
		"😀*",
		"\xff*",
		`^(?!y)`,
		`(?s)^.*$`,
		`(?m)^.*$`,
		`(?i)a*`,
		`(?P<name>.*)`,
		`\A.*`,
		`.*\z`,
		`\Qa\E*`,
		`\p{L}*`,
		`\P{L}*`,
		`\a*`,
		`\x{61}*`,
		`[]a]*`,
		`[^]a]*`,
		`[[:alpha:]]*`,
		`^*`,
		`$?`,
		`\b*`,
		`[unclosed`,
		`a\`,
	}
	for _, pattern := range doesNotMatchAll {
		t.Run("rejects/"+pattern, func(t *testing.T) {
			require.False(t, object.PatternMatchesAllNames(pattern), "expected %q NOT to be recognized as matching all names", pattern)
		})
	}
}

func TestPatternPropertiesCoversAll(t *testing.T) {
	require.False(t, object.PatternPropertiesCoversAll(nil))
	require.False(t, object.PatternPropertiesCoversAll(&openapi3.Schema{}))
	require.False(t, object.PatternPropertiesCoversAll(closedSchema("^x-", "^.*$")))
	require.True(t, object.PatternPropertiesCoversAll(closedSchema("^x-", ".*")))
}

func TestAdditionalPropertiesChange_PatternPropertiesCoversAll(t *testing.T) {
	withPatterns := func(additional *bool, patterns ...string) *openapi3.Schema {
		s := &openapi3.Schema{
			AdditionalProperties: openapi3.BoolSchema{Has: additional},
		}
		if len(patterns) > 0 {
			s.PatternProperties = make(map[string]*openapi3.SchemaRef, len(patterns))
			for _, p := range patterns {
				s.PatternProperties[p] = openapi3.NewSchemaRef("", openapi3.NewStringSchema())
			}
		}
		return s
	}

	makeDiff := func(base, rev *openapi3.Schema) *diff.SchemaDiff {
		return &diff.SchemaDiff{
			Base:                            base,
			Revision:                        rev,
			AdditionalPropertiesAllowedDiff: &diff.ValueDiff{From: base.AdditionalProperties.Has, To: rev.AdditionalProperties.Has},
		}
	}

	t.Run("narrowed suppressed when revision patternProperties covers all", func(t *testing.T) {
		d := makeDiff(withPatterns(nil, ".*"), withPatterns(new(false), ".*"))
		_, _, changed := object.AdditionalProperties.Change(d)
		require.False(t, changed)
	})

	t.Run("narrowed suppressed when universal pattern added alongside additionalProperties false", func(t *testing.T) {
		d := makeDiff(withPatterns(nil), withPatterns(new(false), ".*"))
		_, _, changed := object.AdditionalProperties.Change(d)
		require.False(t, changed)
	})

	t.Run("narrowed reported when universal pattern removed alongside additionalProperties false", func(t *testing.T) {
		d := makeDiff(withPatterns(nil, ".*"), withPatterns(new(false)))
		from, to, changed := object.AdditionalProperties.Change(d)
		require.True(t, changed)
		require.Equal(t, object.ExtraKeysAny, from)
		require.Equal(t, object.ExtraKeysNone, to)
	})

	t.Run("narrowed reported when revision pattern does not cover all", func(t *testing.T) {
		d := makeDiff(withPatterns(nil, "^.*$"), withPatterns(new(false), "^.*$"))
		from, to, changed := object.AdditionalProperties.Change(d)
		require.True(t, changed)
		require.Equal(t, object.ExtraKeysAny, from)
		require.Equal(t, object.ExtraKeysNone, to)
	})

	t.Run("widened suppressed when base patternProperties covers all", func(t *testing.T) {
		d := makeDiff(withPatterns(new(false), ".*"), withPatterns(nil, ".*"))
		_, _, changed := object.AdditionalProperties.Change(d)
		require.False(t, changed)
	})

	t.Run("widened suppressed when universal pattern removed alongside additionalProperties true", func(t *testing.T) {
		d := makeDiff(withPatterns(new(false), ".*"), withPatterns(nil))
		_, _, changed := object.AdditionalProperties.Change(d)
		require.False(t, changed)
	})

	t.Run("widened reported when universal pattern added alongside additionalProperties true", func(t *testing.T) {
		d := makeDiff(withPatterns(new(false)), withPatterns(nil, ".*"))
		from, to, changed := object.AdditionalProperties.Change(d)
		require.True(t, changed)
		require.Equal(t, object.ExtraKeysNone, from)
		require.Equal(t, object.ExtraKeysAny, to)
	})

	t.Run("subschema transitions follow the same rule", func(t *testing.T) {
		base := withPatterns(nil, ".*")
		rev := withPatterns(nil, ".*")
		rev.AdditionalProperties = openapi3.BoolSchema{Schema: openapi3.NewSchemaRef("", openapi3.NewIntegerSchema())}
		d := &diff.SchemaDiff{
			Base:                     base,
			Revision:                 rev,
			AdditionalPropertiesDiff: &diff.SchemaDiff{SchemaAdded: true},
		}
		_, _, changed := object.AdditionalProperties.Change(d)
		require.False(t, changed)
	})
}
