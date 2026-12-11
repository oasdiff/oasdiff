package checker

import (
	"slices"
	"strings"

	"github.com/oasdiff/oasdiff/checker/internal/nullchange"
	"github.com/oasdiff/oasdiff/diff"
)

// Some schema changes are really one change that shows up as several raw
// diffs. For example, making a schema nullable by wrapping it in
// oneOf: [{type: "null"}, X] is one change, but the raw diff shows three:
// the type changed, the enum was removed, and a oneOf was added. Without
// special handling, each would be reported as a separate finding, some with
// the wrong verdict (enum values reported as removed when they were not).
//
// We call such a change a schema transition. The transitions table below
// lists the recognized transitions. Each entry defines:
//
//   - present: how to tell that the transition happened at a schema node.
//   - claims: which kinds of raw findings the transition explains; these
//     are dropped. Findings of other kinds are real changes and are still
//     reported: a single edit can widen a type into a oneOf and also drop
//     an enum value, and only the first is the transition.
//
// The rules that report a transition itself name it in Rule.Transitions. A
// transition never drops the changes of its own reporters, so its finding
// always survives.
//
// Each change records the schema node it was computed from
// (ApiChange.WithSchema), and claimedByTransition decides from that node, so
// checkers contain no suppression logic.
type transition struct {
	// name identifies the transition in the published change model.
	name string
	// description says, for a reader of the model, what document shape the
	// transition recognizes.
	description string
	// present reports whether the transition occurred at this schema node.
	present func(*diff.SchemaDiff) bool
	// claims is the transition's suppression scope: the kinds of raw
	// field changes that are mechanical echoes of the transition at its node
	// and are dropped. Kinds outside the set are independent changes that
	// keep reporting even when the transition is present: the nullable
	// wrapping claims values because its branch is proven equivalent to the
	// base (an enum diff there can only be an echo of the wrap), while
	// list-of-types does not, so an enum change alongside a widened type is
	// still reported.
	//
	// The scope names what is suppressed, not what survives, and by kind
	// rather than by rule: echoes are structural (a transition perturbs
	// specific field families, and a rule's Kind says which family it
	// reads), so a few kinds cover every current and future rule of those
	// families, where the survivor complement would be hundreds of rule ids
	// kept by hand. It also fails in the safe direction: a rule this table
	// doesn't account for keeps reporting, while a stale survivor list would
	// silently swallow findings.
	claims map[Kind]bool
}

// The names of the recognized transitions. A rule that reports one names it
// in Rule.Transitions.
const (
	TransitionNullableWrapping   = "nullable-wrapping"
	TransitionBooleanFalseSchema = "boolean-false-schema"
	TransitionOneOfWrapping      = "oneof-wrapping"
	TransitionListOfTypes        = "list-of-types"
	TransitionNullOnlyTypeChange = "null-only-type-change"
)

var transitions = []transition{
	// Nullable wrapping: base X became oneOf: [{type: "null"}, X], the
	// OpenAPI 3.1 idiom for making a $ref'd schema nullable (see
	// diff.NullableWrappingDiff), or the reverse (the wrapper removed).
	// Claims every raw reflection of the wrap: the type reads as changed,
	// the value and constraint keywords (enum, pattern) read as removed or
	// added since they moved between the top level and the branch, the
	// oneOf reads as added or removed, and for object schemas the branch's
	// properties and required entries read as added or removed. Reported as
	// became-(not-)nullable at every level: body, property, parameter, and
	// parameter property.
	{
		name:        TransitionNullableWrapping,
		description: "a schema X became oneOf: [{type: \"null\"}, X], the OpenAPI 3.1 idiom for making a referenced schema nullable, or the wrapper was removed",
		present:     func(d *diff.SchemaDiff) bool { return !d.NullableWrappingDiff.Empty() },
		claims: map[Kind]bool{
			KindType: true, KindValues: true, KindConstraints: true,
			KindStructure: true, KindExistence: true, KindRequiredness: true,
		},
	},
	// Boolean false schema: the schema at this node was replaced by the
	// JSON Schema boolean `false`, which accepts no instance, or the
	// reverse (see diff.SchemaDiff.AlwaysDiff). Every keyword-level diff at
	// the node is an echo: the boolean side carries no keywords, so the
	// other side's type, values, constraints and structure all read as
	// added or removed, with verdicts derived from the wrong comparison
	// (a type removed by `false` reads as a widening). Reported as
	// schema-became-(not-)false at every level: body, property, parameter,
	// parameter property, and response header. A change to or from `true`
	// claims nothing: `true` accepts what the empty schema accepts, so the
	// keyword-level findings describe it correctly.
	{
		name:        TransitionBooleanFalseSchema,
		description: "the schema at a node was replaced by the JSON Schema boolean false, which accepts no instance, or the reverse",
		present: func(d *diff.SchemaDiff) bool {
			return d.AlwaysDiff != nil && (d.AlwaysDiff.From == false || d.AlwaysDiff.To == false)
		},
		claims: map[Kind]bool{
			KindType: true, KindValues: true, KindConstraints: true,
			KindStructure: true, KindExistence: true, KindRequiredness: true,
		},
	},
	// oneOf wrapping: a concrete object schema became a oneOf of object
	// alternatives (see diff.OneOfWrappingDiff), a breaking restructuring.
	// Claims the raw type change (the wrapper reads as type "any") and the
	// raw oneOf membership changes. Reported as body-wrapped-in-one-of at
	// body level; at property level no dedicated finding exists, so the
	// property one-of-added finding is the reporter (upgrading it to a
	// dedicated finding means moving the transition to that rule).
	{
		name:        TransitionOneOfWrapping,
		description: "a concrete object schema became a oneOf of object alternatives",
		present:     func(d *diff.SchemaDiff) bool { return !d.OneOfWrappingDiff.Empty() },
		claims:      map[Kind]bool{KindType: true, KindStructure: true},
	},
	// List-of-types: a single type became a oneOf/anyOf of scalar types, or
	// back (see diff.ListOfTypesDiff). Claims the raw type change and the raw
	// oneOf/anyOf membership changes. Reported as list-of-types
	// widened/narrowed at every level.
	{
		name:        TransitionListOfTypes,
		description: "a single type became a oneOf or anyOf of scalar types, or the reverse",
		present:     func(d *diff.SchemaDiff) bool { return !d.ListOfTypesDiff.Empty() },
		claims:      map[Kind]bool{KindType: true, KindStructure: true},
	},
	// Null-only type change: "null" was added to or removed from the type
	// set, with no other type or format change (the OpenAPI 3.1
	// type: [string, "null"] form). Claims the raw type change. Reported as
	// became-(not-)nullable.
	{
		name:        TransitionNullOnlyTypeChange,
		description: "null was added to or removed from the type set with no other type or format change, the OpenAPI 3.1 type: [string, \"null\"] form",
		present:     func(d *diff.SchemaDiff) bool { return nullchange.OnlyNullChanged(d.TypeDiff) && d.FormatDiff.Empty() },
		claims:      map[Kind]bool{KindType: true},
	},
}

// dropClaimed removes the changes a recognized transition explains, which the
// transition reports instead.
func dropClaimed(changes Changes) Changes {
	return slices.DeleteFunc(changes, func(change Change) bool {
		apiChange, ok := change.(ApiChange)
		return ok && claimedByTransition(apiChange.Schema(), apiChange.Id)
	})
}

// claimedByTransition reports whether a change with the given rule id,
// computed from the given schema node, is a raw reflection of a recognized
// transition there and should be suppressed.
//
// Kind matching: the caller does not state the change's kind; it is looked up
// from the rule's registry entry (rules.go), so the pairing between a
// transition and the checks it suppresses cannot drift from the rule
// definitions. A change is claimed when some transition present at the node
// claims the change's kind, unless the rule reports that transition. A nil node or an unregistered id never claims, so the failure
// mode of missing plumbing is over-reporting, never a lost finding.
func claimedByTransition(schemaDiff *diff.SchemaDiff, ruleId string) bool {
	if schemaDiff == nil {
		return false
	}
	rule, ok := rulesById()[ruleId]
	if !ok {
		return false
	}
	for _, t := range transitions {
		if t.claims[rule.Kind] && t.present(schemaDiff) && !slices.Contains(rule.Transitions, t.name) {
			return true
		}
	}
	return false
}

// Transition is the published metadata of one recognized schema transition:
// a multi-edit document shape reported as a single change. The recognition
// itself stays in this package; the model carries what it recognizes, which
// kinds of raw findings it claims, and which changes report it.
type Transition struct {
	Name        string
	Description string
	Claims      []Kind
	ReportedBy  []string
}

// GetTransitions returns the metadata of every recognized transition.
func GetTransitions() []Transition {
	result := make([]Transition, 0, len(transitions))
	for _, t := range transitions {
		claims := make([]Kind, 0, len(t.claims))
		for kind := range t.claims {
			claims = append(claims, kind)
		}
		slices.SortFunc(claims, func(a, b Kind) int { return strings.Compare(a.String(), b.String()) })
		result = append(result, Transition{
			Name:        t.name,
			Description: t.description,
			Claims:      claims,
			ReportedBy:  reportedBy(t.name),
		})
	}
	return result
}

// reportedBy returns the ids of the rules that report the transition.
func reportedBy(transition string) []string {
	var result []string
	for _, rule := range GetAllRules() {
		if slices.Contains(rule.Transitions, transition) {
			result = append(result, rule.Id)
		}
	}
	return result
}
