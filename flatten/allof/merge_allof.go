package allof

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/internal/nullability"
)

const (
	FormatErrorMessage           = "unable to resolve Format conflict using default resolver: all Format values must be identical"
	TypeErrorMessage             = "unable to resolve Type conflict: all Type values must be identical"
	DefaultErrorMessage          = "unable to resolve Default conflict: all Default values must be identical"
	ConstErrorMessage            = "unable to resolve Const conflict: all Const values must be identical"
	ContentMediaTypeErrorMessage = "unable to resolve ContentMediaType conflict: all ContentMediaType values must be identical"
	ContentEncodingErrorMessage  = "unable to resolve ContentEncoding conflict: all ContentEncoding values must be identical"
	EnumErrorMessage             = "unable to resolve Enum conflict: intersection of values must be non-empty"

	FormatInt32  = "int32"
	FormatInt64  = "int64"
	FormatFloat  = "float"
	FormatDouble = "double"
)

type SchemaCollection struct {
	Not                  []*openapi3.SchemaRef
	OneOf                []openapi3.SchemaRefs
	AnyOf                []openapi3.SchemaRefs
	Title                []string
	Type                 []openapi3.Types
	Format               []string
	Description          []string
	Enum                 [][]any
	UniqueItems          []bool
	ExclusiveMin         []openapi3.ExclusiveBound
	ExclusiveMax         []openapi3.ExclusiveBound
	Min                  []*float64
	Max                  []*float64
	MultipleOf           []*float64
	MinLength            []uint64
	MaxLength            []*uint64
	Pattern              []string
	MinItems             []uint64
	MaxItems             []*uint64
	Items                []*openapi3.SchemaRef
	Required             [][]string
	Properties           []openapi3.Schemas
	PatternProperties    []openapi3.Schemas
	MinProps             []uint64
	MaxProps             []*uint64
	AdditionalProperties []openapi3.BoolSchema
	Nullable             []bool
	ReadOnly             []bool
	WriteOnly            []bool
	Default              []any
	Const                []any
	MinContains          []*uint64
	MaxContains          []*uint64
	Contains             []*openapi3.SchemaRef
	PropertyNames        []*openapi3.SchemaRef
	ContentMediaType     []string
	ContentEncoding      []string
	DependentRequired    []map[string][]string
}

type state struct {

	// maps original schemas to their merged result schema.
	mergedSchemas map[*openapi3.Schema]*openapi3.Schema

	// indicates whether a reference is circular (true) or non-circular.
	refs map[string]bool

	// after mergeInternal is executed, circularAllOf contains all SchemaRefs which have circular allof.
	circularAllOf openapi3.SchemaRefs

	// pendingAllOf holds the results in circularAllOf whose allOf
	// mergeCircular has not flattened yet.
	pendingAllOf map[*openapi3.Schema]*openapi3.SchemaRef

	// flattening tracks input schemas currently being processed by
	// flattenSchemas, mapping each to the result Value being populated
	// for that call. Re-entry with an in-flight schema short-circuits
	// to that result Value, which breaks recursion through cyclic
	// Properties / Items / Contains / PropertyNames sub-schemas.
	flattening map[*openapi3.Schema]*openapi3.Schema

	// replaced maps a result value the in-flight guard replaced
	// (anchorInFlight) to its replacement, so the merge of an input can be
	// found from the value first recorded for it (writeBack).
	replaced map[*openapi3.Schema]*openapi3.Schema

	// anchored records the SchemaRefs the in-flight guard pointed at a
	// result being populated further up. Such an edge carries no $ref, so a
	// cycle through it has no serialized form until the target is named;
	// MergeSpec names the targets (nameAnchoredCycles).
	anchored []*openapi3.SchemaRef

	// hints maps a result being populated by flattenSchemas to the component
	// names of its inputs, joined in input order. nameAnchoredCycles derives
	// a stable component name from it: a name built from what was merged
	// does not move when unrelated parts of the document change, so the
	// same logical cycle gets the same name in any revision.
	hints map[*openapi3.Schema]string
}

func newState() *state {
	return &state{
		mergedSchemas: map[*openapi3.Schema]*openapi3.Schema{},
		refs:          map[string]bool{},
		circularAllOf: openapi3.SchemaRefs{},
		pendingAllOf:  map[*openapi3.Schema]*openapi3.SchemaRef{},
		flattening:    map[*openapi3.Schema]*openapi3.Schema{},
		replaced:      map[*openapi3.Schema]*openapi3.Schema{},
		hints:         map[*openapi3.Schema]string{},
	}
}

// Merge flattens the allOf chains of a single schema and its subtree. A
// recursive input whose cycle has no name merges to an in-memory cycle with
// no $ref, which does not marshal; MergeSpec, which flattens a whole
// document, additionally names such cycles.
func Merge(schema openapi3.SchemaRef) (*openapi3.Schema, error) {
	state := newState()
	result, err := mergeInternal(state, &schema)
	if err != nil {
		return nil, err
	}
	if err := mergeCircular(state); err != nil {
		return nil, err
	}
	return result.Value, nil
}

// mergeCircular flattens the allOf sets mergeInternal deferred, in the order
// it found them.
func mergeCircular(state *state) error {
	for _, schema := range state.circularAllOf {
		if err := mergeCircularAllOf(state, schema); err != nil {
			return err
		}
	}
	return nil
}

func mergeCircularAllOf(state *state, baseSchemaRef *openapi3.SchemaRef) error {
	if _, ok := state.pendingAllOf[baseSchemaRef.Value]; !ok {
		return nil
	}
	delete(state.pendingAllOf, baseSchemaRef.Value)

	// flattenSchemas reads only the top-level keywords of its inputs, so a
	// subschema whose own allOf is still pending is flattened first. Otherwise
	// the result depends on the order the sets were found in, which follows
	// the order of properties in a map.
	for _, subschema := range baseSchemaRef.Value.AllOf {
		if pending, ok := state.pendingAllOf[subschema.Value]; ok {
			if err := mergeCircularAllOf(state, pending); err != nil {
				return err
			}
		}
	}

	allOfCopy := make(openapi3.SchemaRefs, len(baseSchemaRef.Value.AllOf))
	copy(allOfCopy, baseSchemaRef.Value.AllOf)

	schemaRefs := openapi3.SchemaRefs{baseSchemaRef}
	schemaRefs = append(schemaRefs, baseSchemaRef.Value.AllOf...)
	merged, holder := baseSchemaRef.Value, *baseSchemaRef.Value
	err := flattenSchemas(state, baseSchemaRef, schemaRefs)
	if err != nil {
		return err
	}
	setNullable(baseSchemaRef, merged, &holder, allOfCopy)
	baseSchemaRef.Value.AllOf = nil
	pruneOneOf(state, baseSchemaRef, allOfCopy)
	pruneAnyOf(baseSchemaRef)
	return nil
}

func pruneAnyOf(schema *openapi3.SchemaRef) {
	if len(schema.Value.AnyOf) == 1 && schema.Value.AnyOf[0].Value == schema.Value {
		schema.Value.AnyOf = nil
	}
}

// pruneCircularOneOfInHierarchy prunes the 'oneOf' field from a merged schema when specific conditions are met.
// Pruning criteria:
// - The unmerged schema is a child of another parent schema, through the oneOf field.
// - The unmerged schema contains an 'allOf' field with a circular reference to the parent schema.
// - The merged parent and the merged child schemas contain an identical oneOf field.
// - The merged parent schema contains a non-empty propertyName discriminator field.
func pruneCircularOneOfInHierarchy(state *state, merged *openapi3.SchemaRef, allOf openapi3.SchemaRefs) {
	for _, allOfSchema := range allOf {
		isCircular := state.refs[allOfSchema.Ref]
		if !isCircular {
			continue
		}

		// check if merged is a child of allOfSchemna
		isChild := false
		for _, of := range allOfSchema.Value.OneOf {
			if of.Value == merged.Value {
				isChild = true
			}
		}

		if !isChild {
			continue
		}

		if allOfSchema.Value.Discriminator == nil || allOfSchema.Value.Discriminator.PropertyName == "" {
			continue
		}

		if len(allOfSchema.Value.OneOf) != len(merged.Value.OneOf) {
			continue
		}

		// check if oneOf field of allOfSchema matches the oneOf field of merged
		mismatchFound := false
		for i, of := range allOfSchema.Value.OneOf {
			if of.Value != merged.Value.OneOf[i].Value {
				mismatchFound = true
				break
			}
		}

		if !mismatchFound {
			merged.Value.OneOf = nil
			break
		}
	}
}

func pruneOneOf(state *state, merged *openapi3.SchemaRef, allOf openapi3.SchemaRefs) {
	if len(merged.Value.OneOf) == 1 && merged.Value.OneOf[0].Value == merged.Value {
		merged.Value.OneOf = nil
		return
	}
	pruneCircularOneOfInHierarchy(state, merged, allOf)
}

// Merge replaces objects under AllOf with a flattened equivalent
func mergeInternal(state *state, base *openapi3.SchemaRef) (*openapi3.SchemaRef, error) {
	if base == nil {
		return nil, nil
	}

	// return cached result if this schema has already been merged
	cached, ok := state.mergedSchemas[base.Value]
	if ok {
		return openapi3.NewSchemaRef(base.Ref, cached), nil
	}

	result := openapi3.NewSchemaRef(base.Ref, openapi3.NewSchema())

	// map original schema to result
	state.mergedSchemas[base.Value] = result.Value

	result.Value.Title = base.Value.Title
	result.Value.Type = base.Value.Type
	result.Value.Format = base.Value.Format
	result.Value.Description = base.Value.Description
	result.Value.Enum = base.Value.Enum
	result.Value.UniqueItems = base.Value.UniqueItems
	result.Value.ExclusiveMax = base.Value.ExclusiveMax
	result.Value.ExclusiveMin = base.Value.ExclusiveMin
	result.Value.Nullable = base.Value.Nullable
	result.Value.ReadOnly = base.Value.ReadOnly
	result.Value.WriteOnly = base.Value.WriteOnly
	result.Value.Min = base.Value.Min
	result.Value.Max = base.Value.Max
	result.Value.MultipleOf = base.Value.MultipleOf
	result.Value.MinLength = base.Value.MinLength
	result.Value.Default = base.Value.Default
	result.Value.Const = base.Value.Const
	if base.Value.MinContains != nil {
		result.Value.MinContains = new(*base.Value.MinContains)
	}
	if base.Value.MaxContains != nil {
		result.Value.MaxContains = new(*base.Value.MaxContains)
	}
	result.Value.Contains = base.Value.Contains
	result.Value.PropertyNames = base.Value.PropertyNames
	result.Value.ContentMediaType = base.Value.ContentMediaType
	result.Value.ContentEncoding = base.Value.ContentEncoding
	result.Value.DependentRequired = base.Value.DependentRequired
	// Never combined across allOf subschemas: the outer schema's value is the
	// result. ALLOF.md lists these.
	//
	// They still have to be copied, or a single-schema Merge, where there is
	// nothing to combine, loses them. For the 3.1 keywords that is not a
	// neutral loss: without unevaluatedProperties a closed schema becomes open,
	// and without the conditionals a validation branch disappears. A subschema
	// carrying one of them still loses it, since only the outer schema's value
	// is copied.
	result.Value.Example = base.Value.Example
	result.Value.Deprecated = base.Value.Deprecated
	result.Value.AllowEmptyValue = base.Value.AllowEmptyValue
	result.Value.ExternalDocs = base.Value.ExternalDocs
	result.Value.XML = base.Value.XML
	result.Value.Extensions = base.Value.Extensions
	result.Value.Discriminator = base.Value.Discriminator
	result.Value.If = base.Value.If
	result.Value.Then = base.Value.Then
	result.Value.Else = base.Value.Else
	result.Value.DependentSchemas = base.Value.DependentSchemas
	result.Value.UnevaluatedProperties = base.Value.UnevaluatedProperties
	result.Value.UnevaluatedItems = base.Value.UnevaluatedItems
	result.Value.PatternProperties = base.Value.PatternProperties
	result.Value.PrefixItems = base.Value.PrefixItems
	result.Value.ContentSchema = base.Value.ContentSchema
	result.Value.Examples = base.Value.Examples
	result.Value.SchemaID = base.Value.SchemaID
	result.Value.SchemaDialect = base.Value.SchemaDialect
	result.Value.Anchor = base.Value.Anchor
	result.Value.DynamicRef = base.Value.DynamicRef
	result.Value.DynamicAnchor = base.Value.DynamicAnchor
	result.Value.Comment = base.Value.Comment
	// A boolean schema carries no other keyword, so there is nothing to merge
	// into it and nothing of its own to merge elsewhere; it survives as written.
	result.Value.Always = base.Value.Always

	// Combined across subschemas further down, most restrictive winning, but
	// seeded from the outer schema here: with no siblings to combine there
	// would otherwise be nothing to seed the result with.
	if base.Value.MaxLength != nil {
		result.Value.MaxLength = new(*base.Value.MaxLength)
	}
	result.Value.Pattern = base.Value.Pattern
	result.Value.MinItems = base.Value.MinItems
	if base.Value.MaxItems != nil {
		result.Value.MaxItems = new(*base.Value.MaxItems)
	}
	result.Value.Required = base.Value.Required
	result.Value.MinProps = base.Value.MinProps
	if base.Value.MaxProps != nil {
		result.Value.MaxProps = new(*base.Value.MaxProps)
	}

	// merge all fields of type SchemaRef
	allOf, err := mergeSchemaRefs(state, base.Value.AllOf)
	if err != nil {
		return nil, err
	}
	result.Value.OneOf, err = mergeSchemaRefs(state, base.Value.OneOf)
	if err != nil {
		return nil, err
	}
	result.Value.Items, err = mergeInternal(state, base.Value.Items)
	if err != nil {
		return nil, err
	}
	result.Value.AnyOf, err = mergeSchemaRefs(state, base.Value.AnyOf)
	if err != nil {
		return nil, err
	}
	result.Value.Not, err = mergeInternal(state, base.Value.Not)
	if err != nil {
		return nil, err
	}
	result.Value.Properties, err = mergeProperties(state, base.Value.Properties)
	if err != nil {
		return nil, err
	}
	result.Value.AdditionalProperties, err = mergeAdditionalProperties(state, base.Value.AdditionalProperties)
	if err != nil {
		return nil, err
	}

	if len(base.Value.AllOf) == 0 {
		return result, nil
	}
	updateRefs(state, base.Value.AllOf)
	if isAllOfCircular(state, base.Value.AllOf) {
		state.circularAllOf = append(state.circularAllOf, result)
		state.pendingAllOf[result.Value] = result
		result.Value.AllOf = allOf
		return result, nil
	}

	// flatten merged schemas into a single equivalent schema
	toFlatten := openapi3.SchemaRefs{result}
	toFlatten = append(toFlatten, allOf...)
	merged := result.Value
	err = flattenSchemas(state, result, toFlatten)
	if err != nil {
		return nil, err
	}
	setNullable(result, merged, base.Value, allOf)

	return result, nil
}

func updateRefs(state *state, srefs openapi3.SchemaRefs) {
	for _, s := range srefs {
		if s.Ref != "" {
			_, ok := state.refs[s.Ref]
			if ok {
				continue
			}
			_, ok = state.mergedSchemas[s.Value]
			state.refs[s.Ref] = ok
		}
	}
}

func isAllOfCircular(state *state, srefs openapi3.SchemaRefs) bool {
	for _, s := range srefs {
		if s.Ref == "" {
			continue
		}
		isCircular, ok := state.refs[s.Ref]
		if ok && isCircular {
			return true
		}
	}
	return false
}

func mergeAdditionalProperties(state *state, ap openapi3.BoolSchema) (openapi3.BoolSchema, error) {
	result := openapi3.BoolSchema{}
	if ap.Schema != nil && ap.Schema.Value != nil {
		merged, err := mergeInternal(state, ap.Schema)
		if err != nil {
			return result, err
		}
		result.Schema = merged
	}
	value := true
	ptr := &value
	if ap.Has != nil {
		*ptr = *ap.Has
	} else {
		ptr = nil
	}
	result.Has = ptr
	return result, nil
}

func mergeProperties(state *state, props openapi3.Schemas) (openapi3.Schemas, error) {
	if props == nil {
		return nil, nil
	}
	result := openapi3.Schemas{}
	for k, v := range props {
		merged, err := mergeInternal(state, v)
		if err != nil {
			return nil, err
		}
		result[k] = merged
	}
	return result, nil
}

func mergeSchemaRefs(state *state, srefs openapi3.SchemaRefs) (openapi3.SchemaRefs, error) {
	if srefs == nil {
		return nil, nil
	}
	result := openapi3.SchemaRefs{}
	for _, s := range srefs {
		merged, err := mergeInternal(state, s)
		if err != nil {
			return nil, err
		}
		result = append(result, merged)
	}
	return result, nil
}

// splitInFlight partitions the schemas into the in-flight results that inputs
// already being flattened higher in the call stack stand for, and the rest.
func splitInFlight(state *state, schemas openapi3.SchemaRefs) ([]*openapi3.Schema, openapi3.SchemaRefs) {
	var anchors []*openapi3.Schema
	rest := make(openapi3.SchemaRefs, 0, len(schemas))
	for _, s := range schemas {
		if s == nil || s.Value == nil {
			continue
		}
		if inFlight, ok := state.flattening[s.Value]; ok {
			if !slices.Contains(anchors, inFlight) {
				anchors = append(anchors, inFlight)
			}
		} else {
			rest = append(rest, s)
		}
	}
	return anchors, rest
}

// anchorInFlight cuts the cycles in a set containing schemas that are already
// being flattened higher in the call stack, and reports whether it produced
// the result. Such a schema stands for its in-flight result: a cyclic
// Properties / Items / Contains / PropertyNames link in the input is
// preserved as a cyclic link in the merged output, without infinite
// recursion. A set that is one such schema merges to that in-flight value; a
// set that also carries other schemas keeps their constraints as a residual
// allOf of the anchors and the merge of the rest, unflattened at this node
// but complete. Every anchor edge joins state.anchored so
// nameAnchoredCycles can give it a $ref.
func anchorInFlight(state *state, result *openapi3.SchemaRef, schemas openapi3.SchemaRefs) (bool, error) {
	anchors, rest := splitInFlight(state, schemas)
	if len(anchors) == 0 {
		return false, nil
	}

	if len(anchors) == 1 && len(rest) == 0 {
		state.replaced[result.Value] = anchors[0]
		result.Value = anchors[0]
		state.anchored = append(state.anchored, result)
		return true, nil
	}

	residual := make(openapi3.SchemaRefs, 0, len(anchors)+1)
	for _, anchor := range anchors {
		ref := openapi3.NewSchemaRef("", anchor)
		state.anchored = append(state.anchored, ref)
		residual = append(residual, ref)
	}
	if len(rest) > 0 {
		merged := openapi3.NewSchemaRef("", openapi3.NewSchema())
		if err := flattenSchemas(state, merged, rest); err != nil {
			return true, err
		}
		residual = append(residual, merged)
	}
	result.Value.AllOf = residual
	return true, nil
}

// Given a list of schemas that are free of AllOf or nested AllOf components as input,
// the function produces a single equivalent schema in the resultRef parameter.
func flattenSchemas(state *state, result *openapi3.SchemaRef, schemas []*openapi3.SchemaRef) error {

	// Tier 1: pointer-dedup the input. The same *Schema appearing
	// multiple times contributes nothing extra to the merge and, when
	// the input set reduces to schemas already in flight (Tier 2),
	// trims work the cycle guard would otherwise have to do.
	schemas = dedupSchemaRefsByValue(schemas)

	// Tier 2: cycle guard.
	if done, err := anchorInFlight(state, result, schemas); done || err != nil {
		return err
	}

	state.hints[result.Value] = namingHint(schemas)

	// Mark each non-nil input schema as in-flight, mapped to the
	// result Value being populated for this call. Cleared on return so
	// sibling flattenSchemas calls (different sub-schemas, same
	// inputs) don't see stale markers.
	for _, s := range schemas {
		if s == nil || s.Value == nil {
			continue
		}
		state.flattening[s.Value] = result.Value
	}
	defer func() {
		for _, s := range schemas {
			if s == nil || s.Value == nil {
				continue
			}
			delete(state.flattening, s.Value)
		}
	}()

	collection := collect(schemas)
	var err error

	result.Value.Title = firstOrSecondNonEmpty(collection.Title)
	result.Value.Description = firstOrSecondNonEmpty(collection.Description)
	result.Value = resolveNumberRange(result.Value, &collection)
	result.Value.MinLength = findMaxValueScalar(collection.MinLength)
	result.Value.MaxLength = findMinValuePtr(collection.MaxLength)
	result.Value.MinItems = findMaxValueScalar(collection.MinItems)
	result.Value.MaxItems = findMinValuePtr(collection.MaxItems)
	result.Value.MinProps = findMaxValueScalar(collection.MinProps)
	result.Value.MaxProps = findMinValuePtr(collection.MaxProps)
	result.Value.MinContains = findMaxValuePtr(collection.MinContains)
	result.Value.MaxContains = findMinValuePtr(collection.MaxContains)
	result.Value.Pattern = resolvePattern(collection.Pattern)
	result.Value.Nullable = !hasFalse(collection.Nullable)
	result.Value.ReadOnly = hasTrue(collection.ReadOnly)
	result.Value.WriteOnly = hasTrue(collection.WriteOnly)
	result.Value.Required = resolveRequired(collection.Required)
	result.Value.DependentRequired = resolveDependentRequired(collection.DependentRequired)
	result.Value = resolveMultipleOf(result.Value, &collection)
	result.Value.UniqueItems = resolveUniqueItems(collection.UniqueItems)
	result.Value.Const, err = resolveConst(&collection)
	if err != nil {
		return err
	}
	result.Value.ContentMediaType, err = resolveStringEqual(collection.ContentMediaType, ContentMediaTypeErrorMessage)
	if err != nil {
		return err
	}
	result.Value.ContentEncoding, err = resolveStringEqual(collection.ContentEncoding, ContentEncodingErrorMessage)
	if err != nil {
		return err
	}
	result.Value.Default, err = resolveDefault(&collection)
	if err != nil {
		return err
	}
	result.Value.Enum, err = resolveEnum(collection.Enum)
	if err != nil {
		return err
	}
	result.Value, err = resolveFormat(result.Value, &collection)
	if err != nil {
		return err
	}
	result.Value, err = resolveType(result.Value, &collection)
	if err != nil {
		return err
	}
	result.Value, err = resolveItems(state, result.Value, &collection)
	if err != nil {
		return err
	}
	result.Value, err = resolveContains(state, result.Value, &collection)
	if err != nil {
		return err
	}
	result.Value, err = resolvePropertyNames(state, result.Value, &collection)
	if err != nil {
		return err
	}
	result.Value, err = resolveProperties(state, result.Value, &collection)
	if err != nil {
		return err
	}
	result.Value.PatternProperties, err = resolvePatternProperties(state, &collection)
	if err != nil {
		return err
	}
	result.Value, err = resolveOneOf(state, result.Value, &collection)
	if err != nil {
		return err
	}
	result.Value, err = resolveAnyOf(state, result.Value, &collection)
	if err != nil {
		return err
	}
	result.Value, err = resolveNot(state, result.Value, &collection)
	return err
}

func hasTrue(values []bool) bool {
	for _, val := range values {
		if val {
			return true
		}
	}
	return false
}

// setNullable sets the OpenAPI 3.0 nullable keyword of a schema merged with
// its allOf members. holder is the schema that held the allOf, as it was
// before the merge. The merged schema accepts null when holder says
// nullable: true, the usual way of making a $ref nullable, or when holder has
// no type of its own and its members accept null (see membersNeedNullable).
// A holder with a type and no nullable rejects null whatever its members say.
//
// merged is the schema the merge was writing into. When result no longer
// points at it, the merge stood another schema in for the result (see
// anchorInFlight), and that schema is not this one's to change.
func setNullable(result *openapi3.SchemaRef, merged *openapi3.Schema, holder *openapi3.Schema, members openapi3.SchemaRefs) {
	if result.Value == merged {
		merged.Nullable = holder.Nullable || len(holder.Type.Slice()) == 0 && membersNeedNullable(members)
	}
}

// membersNeedNullable reports whether every allOf member accepts null and at
// least one of them says so with nullable: true. A member accepts null with
// nullable: true, or with no type and nothing else that keeps null out. When
// no member says nullable: true none of them has a type that excludes null,
// so the merged schema accepts null without the keyword.
func membersNeedNullable(members openapi3.SchemaRefs) bool {
	nullable := false
	for _, member := range members {
		if member == nil || member.Value == nil {
			return false
		}
		if member.Value.Nullable {
			nullable = true
			continue
		}
		if len(member.Value.Type.Slice()) > 0 {
			return false
		}
		if accepts, decided := nullability.Accepts(member.Value); !decided || !accepts {
			return false
		}
	}
	return nullable
}

func hasFalse(values []bool) bool {
	for _, val := range values {
		if !val {
			return true
		}
	}
	return false
}

// boundSource records which schema field a numeric bound came from. Needed
// because OpenAPI 3.0 (boolean exclusiveMinimum/Maximum modifying min/max)
// and 3.1 (numeric exclusiveMinimum/Maximum standing alone) round-trip
// through different fields and the merge result has to be emitted in the
// same form it came in.
type boundSource int

const (
	sourceMinMax    boundSource = iota // schema.Min / schema.Max field, optionally with 3.0-style boolean exclusive
	sourceExclusive                    // schema.ExclusiveMin.Value / schema.ExclusiveMax.Value (3.1 numeric)
)

// numericBound is one candidate bound contributed by one schema in the allOf
// collection, normalized so different forms can be compared on a single axis.
type numericBound struct {
	value     float64
	exclusive bool        // true: strict (>, <); false: inclusive (>=, <=)
	source    boundSource // how to emit it back when this candidate wins
}

// collectLowerBounds extracts every effective lower-bound candidate from the
// merged collection. A 3.1 schema with both `minimum` and `exclusiveMinimum`
// contributes two candidates and the more restrictive one wins downstream.
func collectLowerBounds(collection *SchemaCollection) []numericBound {
	var bounds []numericBound
	for i, m := range collection.Min {
		eb := collection.ExclusiveMin[i]
		if m != nil {
			// 3.0: `minimum` plus optional boolean `exclusiveMinimum`.
			// 3.1 with `minimum`: never has Bool set, so IsTrue()==false → inclusive.
			bounds = append(bounds, numericBound{
				value:     *m,
				exclusive: eb.IsTrue(),
				source:    sourceMinMax,
			})
		}
		if eb.Value != nil {
			// 3.1: numeric `exclusiveMinimum`. Always strict.
			bounds = append(bounds, numericBound{
				value:     *eb.Value,
				exclusive: true,
				source:    sourceExclusive,
			})
		}
	}
	return bounds
}

func collectUpperBounds(collection *SchemaCollection) []numericBound {
	var bounds []numericBound
	for i, m := range collection.Max {
		eb := collection.ExclusiveMax[i]
		if m != nil {
			bounds = append(bounds, numericBound{
				value:     *m,
				exclusive: eb.IsTrue(),
				source:    sourceMinMax,
			})
		}
		if eb.Value != nil {
			bounds = append(bounds, numericBound{
				value:     *eb.Value,
				exclusive: true,
				source:    sourceExclusive,
			})
		}
	}
	return bounds
}

// pickMostRestrictive returns the lower-bound candidate that excludes the most
// values. For lower bounds (`upper=false`), the most-restrictive bound is the
// highest one; ties break in favor of the strict (exclusive) variant.
func pickMostRestrictive(bounds []numericBound, upper bool) (numericBound, bool) {
	if len(bounds) == 0 {
		return numericBound{}, false
	}
	best := bounds[0]
	for _, b := range bounds[1:] {
		if upper {
			if b.value < best.value || (b.value == best.value && b.exclusive && !best.exclusive) {
				best = b
			}
		} else {
			if b.value > best.value || (b.value == best.value && b.exclusive && !best.exclusive) {
				best = b
			}
		}
	}
	return best, true
}

// emitLower writes the chosen lower bound back to the schema in its original
// form: 3.0 boolean style if the winner came from `minimum`, 3.1 numeric
// exclusive style if it came from `exclusiveMinimum`.
func emitLower(schema *openapi3.Schema, b numericBound) {
	v := b.value
	if b.source == sourceExclusive {
		schema.Min = nil
		schema.ExclusiveMin = openapi3.ExclusiveBound{Value: &v}
		return
	}
	schema.Min = &v
	if b.exclusive {
		t := true
		schema.ExclusiveMin = openapi3.ExclusiveBound{Bool: &t}
	} else {
		schema.ExclusiveMin = openapi3.ExclusiveBound{}
	}
}

func emitUpper(schema *openapi3.Schema, b numericBound) {
	v := b.value
	if b.source == sourceExclusive {
		schema.Max = nil
		schema.ExclusiveMax = openapi3.ExclusiveBound{Value: &v}
		return
	}
	schema.Max = &v
	if b.exclusive {
		t := true
		schema.ExclusiveMax = openapi3.ExclusiveBound{Bool: &t}
	} else {
		schema.ExclusiveMax = openapi3.ExclusiveBound{}
	}
}

func resolveNumberRange(schema *openapi3.Schema, collection *SchemaCollection) *openapi3.Schema {
	if best, ok := pickMostRestrictive(collectLowerBounds(collection), false); ok {
		emitLower(schema, best)
	} else {
		schema.Min = nil
		schema.ExclusiveMin = openapi3.ExclusiveBound{}
	}
	if best, ok := pickMostRestrictive(collectUpperBounds(collection), true); ok {
		emitUpper(schema, best)
	} else {
		schema.Max = nil
		schema.ExclusiveMax = openapi3.ExclusiveBound{}
	}
	return schema
}

// mergeSubschemas merges sibling subschemas into one: nil entries are
// dropped, duplicates of one schema merge to that schema with its $ref
// intact, and only a genuinely mixed set is flattened into a fresh schema.
// Reusing the lone schema keeps a recursive $ref serializable, where a
// fresh ref-less node whose value the in-flight guard points at an
// ancestor is a cycle the marshaler cannot terminate.
func mergeSubschemas(state *state, refs openapi3.SchemaRefs) (*openapi3.SchemaRef, error) {
	subschemas := openapi3.SchemaRefs{}
	for _, sref := range refs {
		if sref != nil {
			subschemas = append(subschemas, sref)
		}
	}
	subschemas = dedupSchemaRefsByValue(subschemas)
	if len(subschemas) == 0 {
		return nil, nil
	}
	if len(subschemas) == 1 {
		return subschemas[0], nil
	}
	result := openapi3.NewSchemaRef("", openapi3.NewSchema())
	if err := flattenSchemas(state, result, subschemas); err != nil {
		return nil, err
	}
	return result, nil
}

func resolveItems(state *state, schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {
	items, err := mergeSubschemas(state, collection.Items)
	if err != nil {
		return nil, err
	}
	schema.Items = items
	return schema, nil
}

// resolveContains merges OpenAPI 3.1 / JSON Schema 2020-12 `contains`
// subschemas across allOf siblings. `contains` means "at least one array
// item matches the subschema", so the strict allOf semantics are
// "≥1 item matches X AND ≥1 item matches Y" — the two matching items can
// be different. We can't express that as a single subschema, so we
// over-constrain: we recursively flatten X and Y as if wrapped in allOf,
// producing a single subschema that ≥1 item must match. This rejects some
// arrays that the original spec accepts (those where X and Y are matched
// by distinct items) but never accepts an array the original rejects.
// Documented in docs/ALLOF.md.
func resolveContains(state *state, schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {

	merged, err := mergeSubschemas(state, collection.Contains)
	if err != nil {
		return nil, err
	}
	schema.Contains = merged
	return schema, nil
}

// resolvePropertyNames merges OpenAPI 3.1 / JSON Schema 2020-12
// `propertyNames` subschemas across allOf siblings. `propertyNames`
// constrains every property name in an object to validate against the
// subschema. Unlike `contains`, this is a universal quantifier ("every
// name matches"), so the strict allOf semantics are exact: a name must
// match X AND match Y, which is the same as matching Merge(X, Y). We
// recursively flatten X and Y as if wrapped in allOf and emit a single
// `propertyNames`. No over-constraint — the merge is semantically
// faithful.
func resolvePropertyNames(state *state, schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {

	merged, err := mergeSubschemas(state, collection.PropertyNames)
	if err != nil {
		return nil, err
	}
	schema.PropertyNames = merged
	return schema, nil
}

func resolveUniqueItems(values []bool) bool {
	for _, v := range values {
		if v {
			return true
		}
	}
	return false
}

/* MultipleOf */
func gcd(a, b uint64) uint64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}

func lcm(a, b uint64) uint64 {
	return a * b / gcd(a, b)
}

func containsNonInteger(arr []float64) bool {
	for _, num := range arr {
		if num != math.Trunc(num) {
			return true
		}
	}
	return false
}

func resolveMultipleOf(schema *openapi3.Schema, collection *SchemaCollection) *openapi3.Schema {
	values := []float64{}
	for _, v := range collection.MultipleOf {
		// Per OpenAPI / JSON Schema, multipleOf must be > 0. A spec
		// containing 0 or a negative value is invalid; skip rather than
		// panic. Letting 0 through reaches lcm(0, 0) → divide by zero.
		if v == nil || *v <= 0 {
			continue
		}
		values = append(values, *v)
	}
	if len(values) == 0 {
		schema.MultipleOf = nil
		return schema
	}

	factor := 1.0
	for containsNonInteger(values) {
		factor *= 10.0
		for i := range values {
			values[i] *= factor
		}
	}
	uintValues := make([]uint64, len(values))
	for i, val := range values {
		uintValues[i] = uint64(val)
	}
	lcmValue := uintValues[0]
	for _, v := range uintValues {
		lcmValue = lcm(lcmValue, v)
	}
	schema.MultipleOf = new(float64(lcmValue) / factor)
	return schema
}

func hasFalseValue(ap []openapi3.BoolSchema) bool {
	for _, v := range ap {
		if v.Has != nil && !*v.Has {
			return true
		}
	}
	return false
}

// resolve properties which have additionalProperties that are set to false.
func resolveFalseProps(state *state, schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {
	schema = resolveFalseAdditionalProps(schema, collection)
	propsToMerge := getFalsePropsKeys(collection)
	return mergeProps(state, schema, collection, propsToMerge)
}

func resolveFalseAdditionalProps(schema *openapi3.Schema, collection *SchemaCollection) *openapi3.Schema {
	has := false
	schema.AdditionalProperties.Has = &has
	return schema
}

// if there are additionalProperties which are Schemas, they are merged to a single Schema.

func resolveNonFalseAdditionalProps(state *state, schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {
	additionalSchemas := openapi3.SchemaRefs{}
	for _, ap := range collection.AdditionalProperties {
		if ap.Schema != nil {
			additionalSchemas = append(additionalSchemas, ap.Schema)
		}
	}

	schemaRef, err := mergeSubschemas(state, additionalSchemas)
	if err != nil {
		return nil, err
	}
	schema.AdditionalProperties.Has = nil
	schema.AdditionalProperties.Schema = schemaRef
	return schema, nil
}

func resolveNonFalseProps(state *state, schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {
	result, err := resolveNonFalseAdditionalProps(state, schema, collection)
	if err != nil {
		return nil, err
	}
	propsToMerge := getNonFalsePropsKeys(collection)
	return mergeProps(state, result, collection, propsToMerge)
}

// the output is the intersection of all properties keys of schemas which have additionalProperties set to false.
func getFalsePropsKeys(collection *SchemaCollection) []string {
	properties := [][]string{}
	for i, schema := range collection.Properties {
		additionalProps := collection.AdditionalProperties[i].Has
		if additionalProps != nil && !*additionalProps {
			keys := []string{}
			for key := range schema {
				keys = append(keys, key)
			}
			properties = append(properties, keys)
		}
	}
	return findIntersection(properties...)
}

// the output is a list of unique properties keys of all schemas.
func getNonFalsePropsKeys(collection *SchemaCollection) []string {
	keys := []string{}
	for _, schema := range collection.Properties {
		for key := range schema {
			keys = append(keys, key)
		}
	}
	return getUniqueStrings(keys)
}

func getUniqueStrings(input []string) []string {
	uniqueStrings := make(map[string]bool)

	for _, str := range input {
		uniqueStrings[str] = true
	}

	result := []string{}
	for str := range uniqueStrings {
		result = append(result, str)
	}

	return result
}

func resolveProperties(state *state, schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {
	if hasFalseValue(collection.AdditionalProperties) {
		return resolveFalseProps(state, schema, collection)
	} else {
		return resolveNonFalseProps(state, schema, collection)
	}
}

// resolvePatternProperties takes the union of the patterns of the outer schema
// and of every subschema; a pattern declared more than once has its schemas
// merged, the way the values of properties are. A branch with
// additionalProperties set to false rejects every name it does not declare, so
// when such branches exist only the patterns each of them declares are kept.
func resolvePatternProperties(state *state, collection *SchemaCollection) (openapi3.Schemas, error) {
	byPattern := map[string]openapi3.SchemaRefs{}
	for _, patterns := range collection.PatternProperties {
		for pattern, ref := range patterns {
			byPattern[pattern] = append(byPattern[pattern], ref)
		}
	}
	if hasFalseValue(collection.AdditionalProperties) {
		for pattern := range byPattern {
			if !declaredByEveryFalseBranch(collection, pattern) {
				delete(byPattern, pattern)
			}
		}
	}
	if len(byPattern) == 0 {
		return nil, nil
	}
	result := make(openapi3.Schemas, len(byPattern))
	for pattern, refs := range byPattern {
		merged, err := mergeSubschemas(state, refs)
		if err != nil {
			return nil, err
		}
		result[pattern] = merged
	}
	return result, nil
}

// declaredByEveryFalseBranch reports whether every branch with
// additionalProperties set to false declares the pattern.
func declaredByEveryFalseBranch(collection *SchemaCollection, pattern string) bool {
	for i, patterns := range collection.PatternProperties {
		additionalProps := collection.AdditionalProperties[i].Has
		if additionalProps != nil && !*additionalProps {
			if _, ok := patterns[pattern]; !ok {
				return false
			}
		}
	}
	return true
}

func mergeProps(state *state, schema *openapi3.Schema, collection *SchemaCollection, propsToMerge []string) (*openapi3.Schema, error) {
	propsToSchemasMap := map[string]openapi3.SchemaRefs{}
	for _, schema := range collection.Properties {
		for propKey, schemaRef := range schema {
			if slices.Contains(propsToMerge, propKey) {
				propsToSchemasMap[propKey] = append(propsToSchemasMap[propKey], schemaRef)
			}
		}
	}

	result := make(openapi3.Schemas)
	for prop, schemas := range propsToSchemasMap {
		merged, err := mergeSubschemas(state, schemas)
		if err != nil {
			return nil, err
		}
		result[prop] = merged
	}

	if len(result) == 0 {
		result = nil
	}

	schema.Properties = result
	return schema, nil
}

// resolveEnum intersects the enums of the branches that have one. A branch
// with no enum is unconstrained and takes no part in the intersection, while
// an explicit empty enum permits no value at all, so it empties the
// intersection and the branches conflict.
func resolveEnum(values [][]any) ([]any, error) {
	var enums [][]any
	for _, enum := range values {
		if enum == nil {
			continue
		}
		enums = append(enums, enum)
	}
	if len(enums) == 0 {
		return nil, nil
	}
	intersection := findIntersectionOfArrays(enums)
	if len(intersection) == 0 {
		return nil, errors.New(EnumErrorMessage)
	}
	return intersection, nil
}

func resolvePattern(values []string) string {
	patterns := []string{}
	for _, v := range values {
		if len(v) > 0 {
			patterns = append(patterns, v)
		}
	}
	if len(patterns) == 0 {
		return ""
	}
	if len(patterns) == 1 {
		return patterns[0]
	}
	var pattern strings.Builder
	for _, p := range patterns {
		if len(p) > 0 {
			if !isPatternResolved(p) {
				fmt.Fprintf(&pattern, "(?=%s)", p)
			} else {
				pattern.WriteString(p)
			}
		}
	}
	return pattern.String()
}

func isPatternResolved(pattern string) bool {
	match, _ := regexp.MatchString(`^\(\?=.+\)$`, pattern)
	return match
}

func findMaxValueScalar(values []uint64) uint64 {
	max := uint64(0)
	for _, num := range values {
		if num > max {
			max = num
		}
	}
	return max
}

func findMinValuePtr(values []*uint64) *uint64 {
	dvalues := []uint64{}
	for _, v := range values {
		if v != nil {
			dvalues = append(dvalues, *v)
		}
	}
	if len(dvalues) == 0 {
		return nil
	}
	min := uint64(math.MaxUint64)
	for _, num := range dvalues {
		if num < min {
			min = num
		}
	}
	return new(min)
}

// findMaxValuePtr is the upper-bound counterpart to findMinValuePtr: returns
// nil if every value is nil, otherwise the highest non-nil value.
func findMaxValuePtr(values []*uint64) *uint64 {
	var max *uint64
	for _, v := range values {
		if v == nil {
			continue
		}
		if max == nil || *v > *max {
			max = v
		}
	}
	if max == nil {
		return nil
	}
	out := *max
	return &out
}

// resolveType intersects the type sets of the subschemas: a value is valid
// under allOf only if every subschema permits its type.
func resolveType(schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {
	typeSets := filterEmptyTypeSets(collection.Type)
	if len(typeSets) == 0 {
		schema.Type = nil
		return schema, nil
	}
	types := typeSets[0]
	for _, ts := range typeSets[1:] {
		types = intersectTypes(types, ts)
	}
	if len(types) == 0 {
		return schema, errors.New(TypeErrorMessage)
	}
	schema.Type = &types
	return schema, nil
}

// intersectTypes returns the types permitted by both sets, in a's order.
// "integer" is a subset of "number", so their intersection is "integer".
// Exact membership is checked before the numeric-subset rule so that a
// redundant set listing both types does not narrow "number" to "integer".
func intersectTypes(a, b openapi3.Types) openapi3.Types {
	result := openapi3.Types{}
	seen := map[string]struct{}{}
	add := func(t string) {
		if _, ok := seen[t]; !ok {
			seen[t] = struct{}{}
			result = append(result, t)
		}
	}
	for _, t := range a {
		switch {
		case b.Includes(t):
			add(t)
		case t == "number" && b.Includes("integer"),
			t == "integer" && b.Includes("number"):
			add("integer")
		}
	}
	return result
}

func filterEmptyTypeSets(sets []openapi3.Types) []openapi3.Types {
	var result []openapi3.Types
	for _, ts := range sets {
		if filtered := openapi3.Types(filterEmptyStrings(ts)); len(filtered) > 0 {
			result = append(result, filtered)
		}
	}
	return result
}

func resolveFormat(schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {
	formats := filterEmptyStrings(collection.Format)
	if len(formats) == 0 {
		schema.Format = ""
		return schema, nil
	}
	if areFormatsNumeric(formats) {
		schema.Format = resolveNumericFormat(formats)
		return schema, nil
	}
	return defaultFormatResolver(schema, formats)
}

func resolveNumericFormat(formats []string) string {
	orderMap := make(map[string]int)
	orderMap[FormatInt32] = 1
	orderMap[FormatInt64] = 2
	orderMap[FormatFloat] = 3
	orderMap[FormatDouble] = 4
	result := FormatDouble
	for _, format := range formats {
		if orderMap[format] < orderMap[result] {
			result = format
		}
	}
	return result
}

func defaultFormatResolver(schema *openapi3.Schema, formats []string) (*openapi3.Schema, error) {
	if allStringsEqual(formats) {
		schema.Format = formats[0]
		return schema, nil
	}
	return &openapi3.Schema{}, errors.New(FormatErrorMessage)
}

func areFormatsNumeric(values []string) bool {
	for _, val := range values {
		if val != FormatInt32 && val != FormatInt64 && val != FormatFloat && val != FormatDouble {
			return false
		}
	}
	return true
}

func filterEmptyStrings(input []string) []string {
	var result []string

	for _, s := range input {
		if s != "" {
			result = append(result, s)
		}
	}

	return result
}

func allStringsEqual(values []string) bool {
	first := values[0]
	for _, value := range values {
		if first != value {
			return false
		}
	}
	return true
}

func getIntersection(arr1, arr2 []any) []any {
	intersectionMap := make(map[any]bool)
	result := []any{}

	// Mark elements in the first array
	for _, val := range arr1 {
		intersectionMap[val] = true
	}

	// Check if elements in the second array exist in the intersection map
	for _, val := range arr2 {
		if intersectionMap[val] {
			result = append(result, val)
		}
	}

	return result
}

func findIntersectionOfArrays(arrays [][]any) []any {
	if len(arrays) == 0 {
		return nil
	}

	intersection := arrays[0]

	for i := 1; i < len(arrays); i++ {
		intersection = getIntersection(intersection, arrays[i])
	}
	if len(intersection) == 0 {
		return nil
	}
	return intersection
}

func flattenArray(arrays [][]string) []string {
	var result []string

	for i := range arrays {
		for j := 0; j < len(arrays[i]); j++ {
			result = append(result, arrays[i][j])
		}
	}

	return result
}

func resolveRequired(values [][]string) []string {
	flatValues := flattenArray(values)
	uniqueMap := make(map[string]bool)
	var uniqueValues []string
	for _, str := range flatValues {
		if _, found := uniqueMap[str]; !found {
			uniqueMap[str] = true
			uniqueValues = append(uniqueValues, str)
		}
	}
	return uniqueValues
}

// resolveDependentRequired handles 3.1 / JSON Schema 2020-12 `dependentRequired`:
// per-trigger-property maps to a list of properties that must be present when
// the trigger is. Under allOf, every subschema's constraints apply, so we
// take the per-key union of required-property lists (deduplicated).
func resolveDependentRequired(maps []map[string][]string) map[string][]string {
	merged := map[string][]string{}
	seen := map[string]map[string]bool{} // trigger -> set of dependents
	for _, m := range maps {
		for trigger, deps := range m {
			if _, ok := seen[trigger]; !ok {
				seen[trigger] = map[string]bool{}
			}
			for _, dep := range deps {
				if seen[trigger][dep] {
					continue
				}
				seen[trigger][dep] = true
				merged[trigger] = append(merged[trigger], dep)
			}
		}
	}
	if len(merged) == 0 {
		return nil
	}
	return merged
}

func collect(schemas []*openapi3.SchemaRef) SchemaCollection {
	collection := SchemaCollection{}
	for _, s := range schemas {
		if s == nil {
			continue
		}
		collection.Not = append(collection.Not, s.Value.Not)
		collection.AnyOf = append(collection.AnyOf, s.Value.AnyOf)
		collection.OneOf = append(collection.OneOf, s.Value.OneOf)
		collection.Title = append(collection.Title, s.Value.Title)
		if s.Value.Type != nil {
			collection.Type = append(collection.Type, *s.Value.Type)
		}
		collection.Format = append(collection.Format, s.Value.Format)
		collection.Description = append(collection.Description, s.Value.Description)
		collection.Enum = append(collection.Enum, s.Value.Enum)
		collection.UniqueItems = append(collection.UniqueItems, s.Value.UniqueItems)
		collection.ExclusiveMin = append(collection.ExclusiveMin, s.Value.ExclusiveMin)
		collection.ExclusiveMax = append(collection.ExclusiveMax, s.Value.ExclusiveMax)
		collection.Min = append(collection.Min, s.Value.Min)
		collection.Max = append(collection.Max, s.Value.Max)
		collection.MultipleOf = append(collection.MultipleOf, s.Value.MultipleOf)
		collection.MinLength = append(collection.MinLength, s.Value.MinLength)
		collection.MaxLength = append(collection.MaxLength, s.Value.MaxLength)
		collection.Pattern = append(collection.Pattern, s.Value.Pattern)
		collection.MinItems = append(collection.MinItems, s.Value.MinItems)
		collection.MaxItems = append(collection.MaxItems, s.Value.MaxItems)
		collection.Items = append(collection.Items, s.Value.Items)
		collection.Required = append(collection.Required, s.Value.Required)
		collection.Properties = append(collection.Properties, s.Value.Properties)
		collection.PatternProperties = append(collection.PatternProperties, s.Value.PatternProperties)
		collection.MinProps = append(collection.MinProps, s.Value.MinProps)
		collection.MaxProps = append(collection.MaxProps, s.Value.MaxProps)
		collection.AdditionalProperties = append(collection.AdditionalProperties, s.Value.AdditionalProperties)
		collection.Nullable = append(collection.Nullable, s.Value.Nullable)
		collection.ReadOnly = append(collection.ReadOnly, s.Value.ReadOnly)
		collection.WriteOnly = append(collection.WriteOnly, s.Value.WriteOnly)
		collection.Default = append(collection.Default, s.Value.Default)
		collection.Const = append(collection.Const, s.Value.Const)
		collection.MinContains = append(collection.MinContains, s.Value.MinContains)
		collection.MaxContains = append(collection.MaxContains, s.Value.MaxContains)
		collection.Contains = append(collection.Contains, s.Value.Contains)
		collection.PropertyNames = append(collection.PropertyNames, s.Value.PropertyNames)
		collection.ContentMediaType = append(collection.ContentMediaType, s.Value.ContentMediaType)
		collection.ContentEncoding = append(collection.ContentEncoding, s.Value.ContentEncoding)
		collection.DependentRequired = append(collection.DependentRequired, s.Value.DependentRequired)
	}
	return collection
}

// getCombinations calculates the cartesian product of groups of SchemaRefs.
func getCombinations(groups []openapi3.SchemaRefs) []openapi3.SchemaRefs {
	if len(groups) == 0 {
		return []openapi3.SchemaRefs{}
	}
	result := []openapi3.SchemaRefs{{}}
	for _, group := range groups {
		var newResult []openapi3.SchemaRefs
		for _, resultItem := range result {
			for _, ref := range group {
				combination := append(openapi3.SchemaRefs{}, resultItem...)
				combination = append(combination, ref)
				newResult = append(newResult, combination)
			}
		}
		result = newResult
	}
	return result
}

func flattenCombinations(state *state, combinations []openapi3.SchemaRefs) ([]*openapi3.SchemaRef, error) {
	flattened := []*openapi3.SchemaRef{}
	for _, combination := range combinations {
		result := openapi3.NewSchemaRef("", openapi3.NewSchema())
		err := flattenSchemas(state, result, combination)
		if err != nil {
			continue
		}
		flattened = append(flattened, result)
	}
	if len(flattened) == 0 {
		return nil, errors.New("unable to resolve combined schema")
	}
	return flattened, nil
}

func resolveNot(state *state, schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {
	result := filterNilSchemaRef(collection.Not)
	if len(result) == 0 {
		return schema, nil
	}
	if len(result) == 1 {
		schema.Not = result[0]
		return schema, nil
	}
	schema.Not = openapi3.NewSchemaRef("", &openapi3.Schema{
		AnyOf: result,
	})
	return schema, nil
}

func filterNilSchemaRef(refs openapi3.SchemaRefs) openapi3.SchemaRefs {
	result := []*openapi3.SchemaRef{}
	for _, v := range refs {
		if v != nil {
			result = append(result, v)
		}
	}
	return result
}

func filterEmptySchemaRefs(groups []openapi3.SchemaRefs) []openapi3.SchemaRefs {
	result := []openapi3.SchemaRefs{}
	for _, group := range groups {
		if len(group) > 0 {
			result = append(result, group)
		}
	}
	return result
}

// namingHint joins the last segment of each schema's $ref, in input
// order and without repeats: "NodeA_NodeB". Schemas without a $ref
// contribute nothing; an all-inline set yields "".
func namingHint(schemas openapi3.SchemaRefs) string {
	var names []string
	for _, s := range schemas {
		if s == nil || s.Ref == "" {
			continue
		}
		name := s.Ref[strings.LastIndex(s.Ref, "/")+1:]
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return strings.Join(names, "_")
}

// dedupSchemaRefsByValue returns schemas with duplicate Value pointers
// removed (first occurrence kept). Refs with nil or nil Value flow
// through unchanged so callers see the same nil-handling shape.
func dedupSchemaRefsByValue(schemas openapi3.SchemaRefs) openapi3.SchemaRefs {
	if len(schemas) < 2 {
		return schemas
	}
	seen := make(map[*openapi3.Schema]struct{}, len(schemas))
	result := make(openapi3.SchemaRefs, 0, len(schemas))
	for _, s := range schemas {
		if s == nil || s.Value == nil {
			result = append(result, s)
			continue
		}
		if _, ok := seen[s.Value]; ok {
			continue
		}
		seen[s.Value] = struct{}{}
		result = append(result, s)
	}
	return result
}

// deduplicateSchemaRefsGroups removes duplicate groups from the collection.
// Two groups are considered equivalent if they contain the same set of schema references.
// This prevents unnecessary cartesian product expansion when multiple allOf subschemas
// reference the same oneOf/anyOf definition.
// Note: caller (resolveCombinations) already handles len(groups) <= 1 cases.
func deduplicateSchemaRefsGroups(groups []openapi3.SchemaRefs) []openapi3.SchemaRefs {
	seen := make(map[string]bool)
	result := []openapi3.SchemaRefs{}

	for _, group := range groups {
		key := schemaRefsGroupKey(group)
		if !seen[key] {
			seen[key] = true
			result = append(result, group)
		}
	}

	return result
}

// schemaRefsGroupKey generates a unique key for a group of SchemaRefs.
// For referenced schemas, uses the $ref path.
// For inline schemas, uses a string representation of the schema content.
// Note: caller ensures refs is non-empty (via filterEmptySchemaRefs).
func schemaRefsGroupKey(refs openapi3.SchemaRefs) string {
	keys := make([]string, len(refs))
	for i, ref := range refs {
		if ref.Ref != "" {
			keys[i] = ref.Ref
		} else {
			keys[i] = fmt.Sprintf("%v", ref.Value)
		}
	}

	// Sort to ensure order-independent comparison
	sortedKeys := make([]string, len(keys))
	copy(sortedKeys, keys)
	for i := 0; i < len(sortedKeys)-1; i++ {
		for j := i + 1; j < len(sortedKeys); j++ {
			if sortedKeys[i] > sortedKeys[j] {
				sortedKeys[i], sortedKeys[j] = sortedKeys[j], sortedKeys[i]
			}
		}
	}

	return strings.Join(sortedKeys, "|")
}

func resolveAnyOf(state *state, schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {
	refs, err := resolveCombinations(state, collection.AnyOf)
	schema.AnyOf = refs
	return schema, err
}

func resolveOneOf(state *state, schema *openapi3.Schema, collection *SchemaCollection) (*openapi3.Schema, error) {
	refs, err := resolveCombinations(state, collection.OneOf)
	schema.OneOf = refs
	return schema, err
}

func resolveCombinations(state *state, collection []openapi3.SchemaRefs) (openapi3.SchemaRefs, error) {
	groups := filterEmptySchemaRefs(collection)
	if len(groups) == 0 {
		return nil, nil
	}

	// there is only one group of schemas, no need for calculating combinations.
	if len(groups) == 1 {
		return groups[0], nil
	}

	// deduplicate equivalent groups to avoid unnecessary cartesian product expansion
	// e.g., two identical oneOf: [A, B] should not produce [A,A], [A,B], [B,A], [B,B]
	groups = deduplicateSchemaRefsGroups(groups)
	if len(groups) == 1 {
		return groups[0], nil
	}

	combinations := getCombinations(groups)
	flattenedCombinations, err := flattenCombinations(state, combinations)
	if err != nil {
		return nil, err
	}
	return flattenedCombinations, nil
}

func findIntersection(arrays ...[]string) []string {
	if len(arrays) == 0 {
		return nil
	}

	// Create a map to store the elements of the first array
	elementsMap := make(map[string]bool)
	for _, element := range arrays[0] {
		elementsMap[element] = true
	}

	// Iterate through the remaining arrays and update the map
	for _, arr := range arrays[1:] {
		tempMap := make(map[string]bool)
		for _, element := range arr {
			if elementsMap[element] {
				tempMap[element] = true
			}
		}
		elementsMap = tempMap
	}

	intersection := []string{}
	for element := range elementsMap {
		intersection = append(intersection, element)
	}

	return intersection
}

// resolveStringEqual handles 3.1 string-valued schema keywords whose merge
// semantics are simple equality: every non-empty candidate must equal every
// other; otherwise the merged schema is unsatisfiable. Empty string means
// "unset" (matches the kin-openapi convention for these fields).
func resolveStringEqual(values []string, errMessage string) (string, error) {
	first := ""
	for _, v := range values {
		if v == "" {
			continue
		}
		if first == "" {
			first = v
			continue
		}
		if v != first {
			return "", errors.New(errMessage)
		}
	}
	return first, nil
}

func resolveDefault(collection *SchemaCollection) (any, error) {
	values := make([]any, 0)
	for _, v := range collection.Default {
		if v != nil {
			values = append(values, v)
		}
	}
	if len(values) == 0 {
		return nil, nil
	}
	first := values[0]
	for _, v := range values {
		if !reflect.DeepEqual(first, v) {
			return nil, errors.New(DefaultErrorMessage)
		}
	}
	return first, nil
}

// resolveConst handles the OpenAPI 3.1 / JSON Schema 2020-12 `const` keyword.
// `const` constrains the instance to a single value, so under allOf every
// non-nil candidate must be deep-equal to every other; a mismatch is an
// unsatisfiable schema, not a merge ambiguity. Mirrors resolveDefault.
func resolveConst(collection *SchemaCollection) (any, error) {
	values := make([]any, 0)
	for _, v := range collection.Const {
		if v != nil {
			values = append(values, v)
		}
	}
	if len(values) == 0 {
		return nil, nil
	}
	first := values[0]
	for _, v := range values {
		if !reflect.DeepEqual(first, v) {
			return nil, errors.New(ConstErrorMessage)
		}
	}
	return first, nil
}

// FirstOrSecondNonEmpty returns the first non-empty string from the first two elements of a slice.
// If both are empty or the slice is empty, it returns an empty string.
func firstOrSecondNonEmpty(values []string) string {
	if len(values) == 0 {
		return ""
	}
	if len(values) == 1 {
		return values[0]
	}
	if values[0] != "" {
		return values[0]
	}
	return values[1]
}
