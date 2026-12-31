// Package transition recognizes a schema change that shows up as several raw
// diffs, and says which raw findings it explains.
//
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
// (ApiChange.WithSchema), and Claimed decides from that node, so the checks
// contain no suppression logic.
package transition

import (
	"slices"
	"strings"

	"github.com/oasdiff/oasdiff/checker/internal/nullchange"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// Transition is one recognized schema transition.
type Transition struct {
	// Name identifies the transition in the published change model.
	Name string
	// Description says, for a reader of the model, what document shape the
	// transition recognizes.
	Description string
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
	claims map[rules.Kind]bool
}

// The names of the recognized transitions. A rule that reports one names it
// in Rule.Transitions.
const (
	NullableWrapping   = "nullable-wrapping"
	BooleanFalseSchema = "boolean-false-schema"
	OneOfWrapping      = "oneof-wrapping"
	ListOfTypes        = "list-of-types"
	NullOnlyTypeChange = "null-only-type-change"
)

var all = []Transition{
	// Nullable wrapping: base X became oneOf or anyOf: [{type: "null"}, X], the
	// OpenAPI 3.1 idiom for making a $ref'd schema nullable (see
	// diff.NullableWrappingDiff), or the reverse (the wrapper removed).
	// Claims every raw reflection of the wrap: the type reads as changed,
	// the value and constraint keywords (enum, pattern) read as removed or
	// added since they moved between the top level and the branch, the
	// composition reads as added or removed, and for object schemas the branch's
	// properties and required entries read as added or removed. Reported as
	// became-(not-)nullable at every level: body, property, parameter, and
	// parameter property.
	{
		Name:        NullableWrapping,
		Description: "a schema X became oneOf or anyOf: [{type: \"null\"}, X], the OpenAPI 3.1 idiom for making a referenced schema nullable, or the wrapper was removed",
		present:     func(d *diff.SchemaDiff) bool { return !d.NullableWrappingDiff.Empty() },
		claims: map[rules.Kind]bool{
			rules.KindType: true, rules.KindValues: true, rules.KindConstraints: true,
			rules.KindStructure: true, rules.KindExistence: true, rules.KindRequiredness: true,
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
		Name:        BooleanFalseSchema,
		Description: "the schema at a node was replaced by the JSON Schema boolean false, which accepts no instance, or the reverse",
		present: func(d *diff.SchemaDiff) bool {
			return d.AlwaysDiff != nil && (d.AlwaysDiff.From == false || d.AlwaysDiff.To == false)
		},
		claims: map[rules.Kind]bool{
			rules.KindType: true, rules.KindValues: true, rules.KindConstraints: true,
			rules.KindStructure: true, rules.KindExistence: true, rules.KindRequiredness: true,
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
		Name:        OneOfWrapping,
		Description: "a concrete object schema became a oneOf of object alternatives",
		present:     func(d *diff.SchemaDiff) bool { return !d.OneOfWrappingDiff.Empty() },
		claims:      map[rules.Kind]bool{rules.KindType: true, rules.KindStructure: true},
	},
	// List-of-types: a single type became a oneOf/anyOf of scalar types, or
	// back (see diff.ListOfTypesDiff). Claims the raw type change and the raw
	// oneOf/anyOf membership changes. Reported as list-of-types
	// widened/narrowed at every level.
	{
		Name:        ListOfTypes,
		Description: "a single type became a oneOf or anyOf of scalar types, or the reverse",
		present:     func(d *diff.SchemaDiff) bool { return !d.ListOfTypesDiff.Empty() },
		claims:      map[rules.Kind]bool{rules.KindType: true, rules.KindStructure: true},
	},
	// Null-only type change: "null" was added to or removed from the type
	// set, with no other type or format change (the OpenAPI 3.1
	// type: [string, "null"] form). Claims the raw type change. Reported as
	// became-(not-)nullable.
	{
		Name:        NullOnlyTypeChange,
		Description: "null was added to or removed from the type set with no other type or format change, the OpenAPI 3.1 type: [string, \"null\"] form",
		present:     func(d *diff.SchemaDiff) bool { return nullchange.OnlyNullChanged(d.TypeDiff) && d.FormatDiff.Empty() },
		claims:      map[rules.Kind]bool{rules.KindType: true},
	},
}

// Claimed reports whether a change of the given rule, computed from the
// given schema node, is a raw reflection of a recognized
// transition there and should be suppressed.
//
// Kind matching: the caller does not state the change's kind; it is read from
// the rule, so the pairing between a transition and the checks it suppresses
// cannot drift from the rule definitions. A change is claimed when some
// transition present at the node claims the change's kind, unless the rule
// reports that transition. A nil node never claims, so the failure mode of
// missing plumbing is over-reporting, never a lost finding.
func Claimed(schemaDiff *diff.SchemaDiff, rule rules.Rule) bool {
	if schemaDiff == nil {
		return false
	}
	for _, t := range all {
		if t.claims[rule.Kind] && t.present(schemaDiff) && !slices.Contains(rule.Transitions, t.Name) {
			return true
		}
	}
	return false
}

// All returns the recognized transitions.
func All() []Transition {
	return all
}

// Claims returns the kinds of raw findings the transition explains, in a
// fixed order.
func (t Transition) Claims() []rules.Kind {
	claims := make([]rules.Kind, 0, len(t.claims))
	for kind := range t.claims {
		claims = append(claims, kind)
	}
	slices.SortFunc(claims, func(a, b rules.Kind) int { return strings.Compare(a.String(), b.String()) })
	return claims
}
