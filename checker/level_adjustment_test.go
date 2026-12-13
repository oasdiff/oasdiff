package checker_test

import (
	"strings"
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

func guardChanges(t *testing.T, config *checker.Config) checker.Changes {
	t.Helper()
	return changesBetween(t, config, "../data/checker/read_only_guard_base.yaml", "../data/checker/read_only_guard_revision.yaml")
}

func changesBetween(t *testing.T, config *checker.Config, base, revision string, options ...load.Option) checker.Changes {
	t.Helper()
	s1, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource(base), options...)
	require.NoError(t, err)
	s2, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource(revision), options...)
	require.NoError(t, err)

	d, err := diff.GetFromSpecInfo(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	return checker.CheckBackwardCompatibilityUntilLevel(config, d, checker.INFO)
}

// findChangeByText returns the first change with the given id whose rendered
// text contains substr, distinguishing changes that share an id.
func findChangeByText(t *testing.T, changes checker.Changes, id, substr string) checker.Change {
	t.Helper()
	for _, c := range changes {
		if c.GetId() == id && strings.Contains(c.GetUncolorizedText(checker.NewDefaultLocalizer()), substr) {
			return c
		}
	}
	t.Fatalf("no change with id %q and text containing %q", id, substr)
	return nil
}

// An explicit --severity-levels entry claims the whole id: the guard neither
// lowers the overridden level nor attaches its comment, mirroring
// capByDisclaimers.
func TestGuard_OverriddenLevelWins(t *testing.T) {
	changes := guardChanges(t, allChecksConfig(checker.WithSeverityLevels(map[string]checker.Level{
		checker.RequestPropertyPatternAddedId: checker.WARN,
	})))

	readOnly := findChangeByText(t, changes, checker.RequestPropertyPatternAddedId, "`id`")
	require.Equal(t, checker.WARN, readOnly.GetLevel())
	require.NotContains(t, readOnly.GetComment(checker.NewDefaultLocalizer()), "read-only")
}

const negatedComment = "under `not`"

// A level set with --severity-levels is kept under `not` too.
func TestNegatedOverriddenLevelWins(t *testing.T) {
	changes := changesBetween(t, allChecksConfig(checker.WithSeverityLevels(map[string]checker.Level{
		checker.RequestPropertyMinLengthIncreasedId: checker.WARN,
	})), "../data/checker/negated_base.yaml", "../data/checker/negated_revision.yaml")

	negated := findChangeByText(t, changes, checker.RequestPropertyMinLengthIncreasedId, "`excluded/not`")
	require.Equal(t, checker.WARN, negated.GetLevel())
	require.NotContains(t, negated.GetComment(checker.NewDefaultLocalizer()), negatedComment)
}

// A read-only property of a parameter never appears in a request, like a
// read-only property of a request body.
func TestGuard_ReadOnlyParameterProperty(t *testing.T) {
	changes := sharedSchemaChanges(t, "request_parameter_read_only_property", checker.RequestParameterPropertyEnumValueUpdatedCheck)

	levels := map[string]checker.Level{}
	for _, change := range changes {
		require.Equal(t, checker.RequestParameterPropertyEnumValueRemovedId, change.GetId())
		levels[change.(checker.ApiChange).Args[1].(string)] = change.GetLevel()
		if change.GetLevel() == checker.INFO {
			require.Contains(t, change.GetComment(checker.NewLocalizer("en")), "read-only")
		}
	}
	require.Equal(t, map[string]checker.Level{"id": checker.INFO, "status": checker.ERR}, levels)
}

func TestGuard_ReadOnlyRequestHeaderProperty(t *testing.T) {
	changes := sharedSchemaChanges(t, "request_parameter_read_only_property", checker.RequestHeaderPropertyBecameRequiredCheck)

	require.Len(t, changes, 1)
	require.Equal(t, checker.RequestHeaderPropertyBecameRequiredId, changes[0].GetId())
	require.Equal(t, checker.INFO, changes[0].GetLevel())
	require.Contains(t, changes[0].GetComment(checker.NewLocalizer("en")), "read-only")
}

const (
	requestUnevaluatedPropertiesFalseComment  = "The object has `unevaluatedProperties: false`, so a request that still sends the property is rejected."
	responseUnevaluatedPropertiesFalseComment = "The object had `unevaluatedProperties: false`, so a client that validates the response rejects the new property."
)

// changesByFirstArg indexes changes by their first argument, the name of the
// property a property change is about.
func changesByFirstArg(changes checker.Changes) map[string]checker.Change {
	result := map[string]checker.Change{}
	for _, change := range changes {
		result[change.(checker.ApiChange).Args[0].(string)] = change
	}
	return result
}

// A level set with --severity-levels is kept.
func TestAdditionalPropertiesFalse_OverriddenLevelWins(t *testing.T) {
	config := allChecksConfig(checker.WithSeverityLevels(map[string]checker.Level{checker.ResponseOptionalPropertyAddedId: checker.WARN}))
	changes := changesByFirstArg(changesBetween(t, config, "../data/checker/closed_object_base.yaml", "../data/checker/closed_object_revision.yaml"))

	require.Equal(t, checker.WARN, changes["closed/y"].GetLevel())
	require.Empty(t, changes["closed/y"].GetComment(checker.NewDefaultLocalizer()))
}

// unevaluatedProperties: false closes a response object like
// additionalProperties: false, and also closes schemas applied in place through
// allOf, anyOf and oneOf. A property already evaluated by the closing schema,
// matched by patternProperties, admitted by additionalProperties: true on a
// branch, nested under a property, or on an object whose unevaluatedProperties
// is a subschema stays info. An addition under an unflattened allOf is capped
// at warning by the allOf disclaimer, and becomes an error with --flatten-allof.
func TestUnevaluatedPropertiesFalse_ResponsePropertyAdded(t *testing.T) {
	changes := changesByFirstArg(changesBetween(t, allChecksConfig(),
		"../data/checker/closed_object_unevaluated_base.yaml", "../data/checker/closed_object_unevaluated_revision.yaml"))
	l := checker.NewDefaultLocalizer()

	require.Equal(t, checker.ResponseOptionalPropertyAddedId, changes["b"].GetId())
	require.Equal(t, checker.ERR, changes["b"].GetLevel())
	require.Equal(t, responseUnevaluatedPropertiesFalseComment, changes["b"].GetComment(l))

	require.Equal(t, checker.ResponseRequiredPropertyAddedId, changes["req"].GetId())
	require.Equal(t, checker.ERR, changes["req"].GetLevel())
	require.Equal(t, responseUnevaluatedPropertiesFalseComment, changes["req"].GetComment(l))

	require.Equal(t, checker.ERR, changes["oneOf[#/components/schemas/BranchA]/extra"].GetLevel())
	require.Equal(t, responseUnevaluatedPropertiesFalseComment, changes["oneOf[#/components/schemas/BranchA]/extra"].GetComment(l))

	require.Equal(t, checker.ERR, changes["anyOf[#/components/schemas/BranchC]/extra_any"].GetLevel())
	require.Equal(t, responseUnevaluatedPropertiesFalseComment, changes["anyOf[#/components/schemas/BranchC]/extra_any"].GetComment(l))

	require.Equal(t, checker.ERR, changes["other"].GetLevel())
	require.Equal(t, responseUnevaluatedPropertiesFalseComment, changes["other"].GetComment(l))

	require.Equal(t, checker.WARN, changes["allOf[#/components/schemas/Parent]/p2"].GetLevel())
	require.Contains(t, changes["allOf[#/components/schemas/Parent]/p2"].GetComment(l), responseUnevaluatedPropertiesFalseComment)

	for _, openProp := range []string{
		"nested/y",
		"allOf[#/components/schemas/Parent]/shadow",
		"x-trace",
		"allOf[#/components/schemas/OpenBase]/open_prop",
		"s",
	} {
		require.Equal(t, checker.INFO, changes[openProp].GetLevel(), openProp)
		require.NotContains(t, changes[openProp].GetComment(l), "unevaluatedProperties", openProp)
	}
}

// With --flatten-allof, the addition through allOf has no allOf disclaimer and
// is reported as an error.
func TestUnevaluatedPropertiesFalse_ResponsePropertyAddedFlattened(t *testing.T) {
	changes := changesByFirstArg(changesBetween(t, allChecksConfig(),
		"../data/checker/closed_object_unevaluated_base.yaml", "../data/checker/closed_object_unevaluated_revision.yaml",
		load.WithFlattenAllOf()))
	l := checker.NewDefaultLocalizer()

	require.Equal(t, checker.ERR, changes["b"].GetLevel())
	require.Equal(t, checker.ERR, changes["p2"].GetLevel())
	require.Equal(t, responseUnevaluatedPropertiesFalseComment, changes["p2"].GetComment(l))
	require.Equal(t, checker.ERR, changes["oneOf[#/components/schemas/BranchA]/extra"].GetLevel())
	require.Equal(t, checker.ERR, changes["anyOf[#/components/schemas/BranchC]/extra_any"].GetLevel())
	require.Equal(t, checker.INFO, changes["s"].GetLevel())
}

// Removing a property from a response object closed by unevaluatedProperties is
// not affected by unevaluatedProperties: false.
func TestUnevaluatedPropertiesFalse_ResponsePropertyRemoved(t *testing.T) {
	l := checker.NewDefaultLocalizer()
	for _, change := range changesBetween(t, allChecksConfig(),
		"../data/checker/closed_object_unevaluated_revision.yaml", "../data/checker/closed_object_unevaluated_base.yaml") {
		require.NotContains(t, change.GetComment(l), "unevaluatedProperties")
	}
}

// A property removed from a request object with unevaluatedProperties: false is
// an error, directly or through allOf, unless patternProperties or the closing
// schema still evaluates the name. Under `not`, the effect is reversed on both
// sides.
func TestUnevaluatedPropertiesFalse_RequestPropertyRemovedAndUnderNot(t *testing.T) {
	changes := changesByFirstArg(changesBetween(t, singleCheckConfig(checker.RequestPropertyUpdatedCheck),
		"../data/checker/request_property_removed_unevaluated_base.yaml", "../data/checker/request_property_removed_unevaluated_revision.yaml"))
	l := checker.NewDefaultLocalizer()
	negatedComment := " The schema is under `not`, which reverses the effect of the change."

	require.Equal(t, checker.ERR, changes["gone"].GetLevel())
	require.Equal(t, requestUnevaluatedPropertiesFalseComment, changes["gone"].GetComment(l))
	require.Equal(t, checker.WARN, changes["x-trace"].GetLevel())
	require.Equal(t, checker.WARN, changes["open/gone"].GetLevel())
	require.Empty(t, changes["open/gone"].GetComment(l))

	// Composed allOf closure: p_gone is capped at WARN unflattened with comment;
	// shadow is still declared on Child so it has no unevaluatedProperties comment.
	require.Equal(t, checker.WARN, changes["allOf[#/components/schemas/Parent]/p_gone"].GetLevel())
	require.Contains(t, changes["allOf[#/components/schemas/Parent]/p_gone"].GetComment(l), requestUnevaluatedPropertiesFalseComment)
	require.Equal(t, checker.WARN, changes["allOf[#/components/schemas/Parent]/shadow"].GetLevel())
	require.NotContains(t, changes["allOf[#/components/schemas/Parent]/shadow"].GetComment(l), "unevaluatedProperties")

	// Under `not` on the request side: reversed to INFO with both comments.
	require.Equal(t, checker.INFO, changes["/not/b"].GetLevel())
	require.Equal(t, requestUnevaluatedPropertiesFalseComment+negatedComment, changes["/not/b"].GetComment(l))

	// With --flatten-allof, p_gone becomes ERR.
	flattened := changesByFirstArg(changesBetween(t, singleCheckConfig(checker.RequestPropertyUpdatedCheck),
		"../data/checker/request_property_removed_unevaluated_base.yaml", "../data/checker/request_property_removed_unevaluated_revision.yaml",
		load.WithFlattenAllOf()))
	require.Equal(t, checker.ERR, flattened["p_gone"].GetLevel())
	require.Equal(t, requestUnevaluatedPropertiesFalseComment, flattened["p_gone"].GetComment(l))

	// Parameter object with unevaluatedProperties: false.
	paramChanges := changesBetween(t, singleCheckConfig(checker.RequestParameterPropertyUpdatedCheck),
		"../data/checker/request_property_removed_unevaluated_base.yaml", "../data/checker/request_property_removed_unevaluated_revision.yaml")
	levels := map[string]checker.Level{}
	for _, change := range paramChanges {
		require.Equal(t, checker.RequestParameterPropertyRemovedId, change.GetId())
		levels[change.(checker.ApiChange).Args[2].(string)] = change.GetLevel()
	}
	require.Equal(t, map[string]checker.Level{"filter": checker.ERR, "sort": checker.WARN}, levels)

	// Under `not` on the response side: reversed to INFO with both comments.
	respChanges := changesBetween(t, singleCheckConfig(checker.ResponseOptionalPropertyUpdatedCheck),
		"../data/checker/request_property_removed_unevaluated_base.yaml", "../data/checker/request_property_removed_unevaluated_revision.yaml")
	added := requireChange(t, respChanges, checker.ResponseOptionalPropertyAddedId)
	require.Equal(t, checker.INFO, added.GetLevel())
	require.Equal(t, responseUnevaluatedPropertiesFalseComment+negatedComment, added.GetComment(l))
}
