package checker_test

import (
	"strings"
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

func guardChanges(t *testing.T, config *checker.Config) checker.Changes {
	t.Helper()
	return changesBetween(t, config, "../data/checker/read_only_guard_base.yaml", "../data/checker/read_only_guard_revision.yaml")
}

func changesBetween(t *testing.T, config *checker.Config, base, revision string) checker.Changes {
	t.Helper()
	s1, err := open(base)
	require.NoError(t, err)
	s2, err := open(revision)
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)

	return checker.CheckBackwardCompatibilityUntilLevel(config, d, osm, checker.INFO)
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

// A pattern added to a read-only request property is reported at info with a
// comment naming the reason, while the same edit on an ordinary sibling
// property keeps the rule's level. The check has no read-only logic of its
// own; adjustLevel derives the verdict.
func TestGuard_ReadOnlyRequestProperty(t *testing.T) {
	changes := guardChanges(t, allChecksConfig())

	readOnly := findChangeByText(t, changes, checker.RequestPropertyPatternAddedId, "`id`")
	require.Equal(t, checker.INFO, readOnly.GetLevel())
	require.Contains(t, readOnly.GetComment(checker.NewDefaultLocalizer()), "read-only")

	plain := findChangeByText(t, changes, checker.RequestPropertyPatternAddedId, "`name`")
	require.Equal(t, checker.ERR, plain.GetLevel())
	require.NotContains(t, plain.GetComment(checker.NewDefaultLocalizer()), "read-only")
}

// The write-only mirror: a type change on a write-only response property is
// nullified because the property never appears in responses, even though the
// change is otherwise incomparable and an error. The same property in the
// request body keeps the error: write-only protects only the response side.
func TestGuard_WriteOnlyResponseProperty(t *testing.T) {
	changes := guardChanges(t, allChecksConfig())

	writeOnly := findChangeByText(t, changes, checker.ResponsePropertyTypeChangedId, "`secret`")
	require.Equal(t, checker.INFO, writeOnly.GetLevel())
	require.Contains(t, writeOnly.GetComment(checker.NewDefaultLocalizer()), "write-only")

	request := findChangeByText(t, changes, checker.RequestPropertyTypeChangedId, "`secret`")
	require.Equal(t, checker.ERR, request.GetLevel())
	require.NotContains(t, request.GetComment(checker.NewDefaultLocalizer()), "write-only")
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

// The fixture raises the minLength of two shared schemas from 5 to 10. Under
// one `not` the change accepts more values, so it is safe in a request and
// breaking in a response, the reverse of its rule's level. A schema used both
// plainly and under `not` is reported once for each, and under two `not`s the
// change keeps its rule's level.
func TestNegated(t *testing.T) {
	changes := changesBetween(t, allChecksConfig(), "../data/checker/negated_base.yaml", "../data/checker/negated_revision.yaml")
	l := checker.NewDefaultLocalizer()

	plain := findChangeByText(t, changes, checker.RequestPropertyMinLengthIncreasedId, "`plain`")
	require.Equal(t, checker.ERR, plain.GetLevel())
	require.NotContains(t, plain.GetComment(l), negatedComment)

	negated := findChangeByText(t, changes, checker.RequestPropertyMinLengthIncreasedId, "`excluded/not`")
	require.Equal(t, checker.INFO, negated.GetLevel())
	require.Contains(t, negated.GetComment(l), negatedComment)

	twice := findChangeByText(t, changes, checker.RequestPropertyMinLengthIncreasedId, "`twice/not/not`")
	require.Equal(t, checker.ERR, twice.GetLevel())
	require.NotContains(t, twice.GetComment(l), negatedComment)

	response := findChangeByText(t, changes, "response-property-min-length-increased", "`excluded/not`")
	require.Equal(t, checker.ERR, response.GetLevel())
	require.Contains(t, response.GetComment(l), negatedComment)
}

// The opposite edit: lowering minLength under `not` accepts fewer values, so
// a change whose rule is info in a request is reported as an error.
func TestNegatedRaisesLevel(t *testing.T) {
	changes := changesBetween(t, allChecksConfig(), "../data/checker/negated_revision.yaml", "../data/checker/negated_base.yaml")
	l := checker.NewDefaultLocalizer()

	plain := findChangeByText(t, changes, checker.RequestPropertyMinLengthDecreasedId, "`plain`")
	require.Equal(t, checker.INFO, plain.GetLevel())

	negated := findChangeByText(t, changes, checker.RequestPropertyMinLengthDecreasedId, "`excluded/not`")
	require.Equal(t, checker.ERR, negated.GetLevel())
	require.Contains(t, negated.GetComment(l), negatedComment)
}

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
	requestAdditionalPropertiesFalseComment  = "The object has `additionalProperties: false`, so a request that still sends the property is rejected."
	responseAdditionalPropertiesFalseComment = "The object had `additionalProperties: false`, so a client that validates the response rejects the new property."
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

// A property added to a response object that had additionalProperties: false
// is an error, required or optional and at any depth: a client that validates
// the response rejects the new key. It keeps the id of the addition, and the
// comment says why. On an open object it is info.
func TestAdditionalPropertiesFalse_ResponsePropertyAdded(t *testing.T) {
	changes := changesByFirstArg(changesBetween(t, allChecksConfig(), "../data/checker/closed_object_base.yaml", "../data/checker/closed_object_revision.yaml"))
	l := checker.NewDefaultLocalizer()
	require.Len(t, changes, 3)

	required := changes["b"]
	require.Equal(t, checker.ResponseRequiredPropertyAddedId, required.GetId())
	require.Equal(t, checker.ERR, required.GetLevel())
	require.Equal(t, responseAdditionalPropertiesFalseComment, required.GetComment(l))

	optional := changes["closed/y"]
	require.Equal(t, checker.ResponseOptionalPropertyAddedId, optional.GetId())
	require.Equal(t, checker.ERR, optional.GetLevel())
	require.Equal(t, responseAdditionalPropertiesFalseComment, optional.GetComment(l))

	open := changes["open/y"]
	require.Equal(t, checker.ResponseOptionalPropertyAddedId, open.GetId())
	require.Equal(t, checker.INFO, open.GetLevel())
	require.Empty(t, open.GetComment(l))
}

// additionalProperties does not apply to a name that patternProperties
// matches, so a property with such a name was admitted before and its
// addition is info. One that no pattern matches is the error.
func TestAdditionalPropertiesFalse_PatternAdmitsTheName(t *testing.T) {
	changes := changesByFirstArg(changesBetween(t, allChecksConfig(), "../data/checker/closed_object_pattern_base.yaml", "../data/checker/closed_object_pattern_revision.yaml"))

	require.Equal(t, checker.INFO, changes["x-trace"].GetLevel())
	require.Equal(t, checker.ERR, changes["b"].GetLevel())
}

// A property removed from a response object is a removal like any other:
// that the object allows no additional properties does not bear on it.
func TestAdditionalPropertiesFalse_ResponsePropertyRemoved(t *testing.T) {
	l := checker.NewDefaultLocalizer()
	for _, change := range changesBetween(t, allChecksConfig(), "../data/checker/closed_object_revision.yaml", "../data/checker/closed_object_base.yaml") {
		require.NotContains(t, change.GetComment(l), "additionalProperties")
	}
}

// A property removed from a request object that has additionalProperties:
// false is an error: a request that still sends it is rejected. On an open
// object it stays the warning, as it does for a name that patternProperties
// still admits. A readOnly property was never sent.
func TestAdditionalPropertiesFalse_RequestPropertyRemoved(t *testing.T) {
	changes := changesByFirstArg(changesBetween(t, singleCheckConfig(checker.RequestPropertyUpdatedCheck),
		"../data/checker/request_property_removed_closed_base.yaml", "../data/checker/request_property_removed_closed_revision.yaml"))
	l := checker.NewDefaultLocalizer()
	require.Len(t, changes, 3)

	for name, change := range changes {
		require.Equal(t, checker.RequestPropertyRemovedId, change.GetId(), name)
	}
	require.Equal(t, checker.ERR, changes["gone"].GetLevel())
	require.Equal(t, requestAdditionalPropertiesFalseComment, changes["gone"].GetComment(l))
	require.Equal(t, checker.WARN, changes["x-trace"].GetLevel())
	require.Equal(t, checker.WARN, changes["open/gone"].GetLevel())
	require.Empty(t, changes["open/gone"].GetComment(l))
}

// The same for a parameter's object.
func TestAdditionalPropertiesFalse_RequestParameterPropertyRemoved(t *testing.T) {
	changes := changesBetween(t, singleCheckConfig(checker.RequestParameterPropertyUpdatedCheck),
		"../data/checker/request_property_removed_closed_base.yaml", "../data/checker/request_property_removed_closed_revision.yaml")

	levels := map[string]checker.Level{}
	for _, change := range changes {
		require.Equal(t, checker.RequestParameterPropertyRemovedId, change.GetId())
		levels[change.(checker.ApiChange).Args[2].(string)] = change.GetLevel()
	}
	require.Equal(t, map[string]checker.Level{"filter": checker.ERR, "sort": checker.WARN}, levels)
}

// A level set with --severity-levels is kept.
func TestAdditionalPropertiesFalse_OverriddenLevelWins(t *testing.T) {
	config := allChecksConfig(checker.WithSeverityLevels(map[string]checker.Level{checker.ResponseOptionalPropertyAddedId: checker.WARN}))
	changes := changesByFirstArg(changesBetween(t, config, "../data/checker/closed_object_base.yaml", "../data/checker/closed_object_revision.yaml"))

	require.Equal(t, checker.WARN, changes["closed/y"].GetLevel())
	require.Empty(t, changes["closed/y"].GetComment(checker.NewDefaultLocalizer()))
}

// Under `not` the effect of additionalProperties: false is reversed. A
// property removed from the closed object makes the schema inside `not`
// accept less, so the request accepts more. A property added to it makes the
// schema inside `not` accept more, so the response may contain less.
func TestAdditionalPropertiesFalse_UnderNot(t *testing.T) {
	changes := changesBetween(t, allChecksConfig(),
		"../data/checker/closed_object_under_not_base.yaml", "../data/checker/closed_object_under_not_revision.yaml")
	l := checker.NewDefaultLocalizer()
	negatedComment := " The schema is under `not`, which reverses the effect of the change."
	require.Len(t, changes, 2)

	removed := requireChange(t, changes, checker.RequestPropertyRemovedId)
	require.Equal(t, checker.INFO, removed.GetLevel())
	require.Equal(t, requestAdditionalPropertiesFalseComment+negatedComment, removed.GetComment(l))

	added := requireChange(t, changes, checker.ResponseOptionalPropertyAddedId)
	require.Equal(t, checker.INFO, added.GetLevel())
	require.Equal(t, responseAdditionalPropertiesFalseComment+negatedComment, added.GetComment(l))
}
