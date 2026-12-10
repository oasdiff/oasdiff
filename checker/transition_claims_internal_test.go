package checker

import (
	"testing"

	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// Every transition must have a rule that reports it, since a transition with
// no reporter would silence changes with no finding, and every transition a
// rule names must be a recognized one.
func TestTransitionReportersRegistered(t *testing.T) {
	recognized := map[string]bool{}
	for _, tr := range transitions {
		recognized[tr.name] = true
		require.NotEmpty(t, reportedBy(tr.name), "no rule reports the transition %q", tr.name)
	}
	for _, rule := range GetAllRules() {
		for _, name := range rule.Transitions {
			require.True(t, recognized[name], "rule %q reports the unrecognized transition %q", rule.Id, name)
		}
	}
}

func TestClaimedByTransition(t *testing.T) {
	nullable := &diff.SchemaDiff{NullableWrappingDiff: &diff.NullableWrappingDiff{NullabilityAdded: true}}
	listOfTypes := &diff.SchemaDiff{ListOfTypesDiff: &diff.ListOfTypesDiff{Added: []string{"integer"}}}
	nullTypeOnly := &diff.SchemaDiff{TypeDiff: &diff.StringsDiff{Added: []string{"null"}}}

	// The nullable wrapping claims every raw reflection of the wrap; kinds are
	// derived from each rule's registry entry.
	require.True(t, claimedByTransition(nullable, RequestPropertyTypeChangedId), "type")
	require.True(t, claimedByTransition(nullable, RequestPropertyEnumValueRemovedId), "values")
	require.True(t, claimedByTransition(nullable, RequestPropertyPatternRemovedId), "constraints")
	require.True(t, claimedByTransition(nullable, RequestPropertyOneOfAddedId), "structure")
	require.True(t, claimedByTransition(nullable, RequestPropertyRemovedId),
		"existence: an object's properties read as removed when it is wrapped")
	require.True(t, claimedByTransition(nullable, RequestPropertyBecameRequiredId),
		"requiredness: required entries move between the top level and the branch")
	require.False(t, claimedByTransition(nullable, RequestPropertyDeprecatedId),
		"lifecycle changes are not reflections of the wrap and keep reporting")

	// A list-of-types transition claims the type and structure reflections but
	// not values: an enum change there is a real change.
	require.True(t, claimedByTransition(listOfTypes, RequestPropertyTypeChangedId))
	require.True(t, claimedByTransition(listOfTypes, RequestPropertyOneOfAddedId))
	require.False(t, claimedByTransition(listOfTypes, RequestPropertyEnumValueRemovedId))

	// A null-only type change claims only the type reflection.
	require.True(t, claimedByTransition(nullTypeOnly, RequestPropertyTypeChangedId))
	require.False(t, claimedByTransition(nullTypeOnly, RequestPropertyOneOfAddedId))

	// The reporter exemption: a transition never claims its own reporters,
	// regardless of the kind they are registered under.
	require.False(t, claimedByTransition(listOfTypes, RequestPropertyListOfTypesWidenedId),
		"a KindType reporter at its own KindType-claiming transition still reports")
	require.True(t, claimedByTransition(nullable, RequestParameterListOfTypesWidenedId),
		"the parameter list-of-types finding yields to the dedicated parameter became-nullable reporter")
	require.False(t, claimedByTransition(nullable, RequestParameterBecameNullableId),
		"the parameter became-nullable finding is the nullable transition's parameter-level reporter")
	require.True(t, claimedByTransition(nullable, RequestPropertyListOfTypesWidenedId),
		"the property list-of-types finding yields to became-nullable")

	// Missing plumbing never claims: over-reporting, not a lost finding.
	require.False(t, claimedByTransition(nil, RequestPropertyEnumValueRemovedId), "no schema node")
	require.False(t, claimedByTransition(nullable, "no-such-rule"), "unregistered id")
	require.False(t, claimedByTransition(&diff.SchemaDiff{}, RequestPropertyTypeChangedId), "no transition present")

	// A change keeps the last node recorded for it, and is claimed from that
	// node: a property's own diff replaces the body's it was first given.
	change := ApiChange{Id: RequestPropertyEnumValueRemovedId}.WithSchema(nil, &diff.SchemaDiff{}, "").WithSchema(nil, nullable, "")
	require.True(t, claimedByTransition(change.Schema(), change.Id))
	change = ApiChange{Id: RequestPropertyEnumValueRemovedId}.WithSchema(nil, nullable, "").WithSchema(nil, nil, "")
	require.False(t, claimedByTransition(change.Schema(), change.Id))
}

// The claimed change goes, and the others pass through.
func TestDropClaimed(t *testing.T) {
	nullable := &diff.SchemaDiff{NullableWrappingDiff: &diff.NullableWrappingDiff{NullabilityAdded: true}}
	claimed := ApiChange{Id: RequestPropertyEnumValueRemovedId}.WithSchema(nil, nullable, "")
	kept := ApiChange{Id: RequestParameterBecameNullableId}.WithSchema(nil, nullable, "")
	component := ComponentChange{Id: APIComponentsSecurityComponentOauthUrlUpdatedId}

	result := dropClaimed(Changes{claimed, kept, component})

	require.Len(t, result, 2)
	require.Equal(t, RequestParameterBecameNullableId, result[0].GetId())
	require.Equal(t, component, result[1])
}
