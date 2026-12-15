package diff

import (
	"cmp"
	"slices"
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/utils"
)

/*
SubschemasDiff describes the changes between a pair of subschemas under AllOf, AnyOf or OneOf
[oneOf, anyOf, allOf]: https://swagger.io/docs/specification/data-models/oneof-anyof-allof-not/
[Schema Objects]: https://swagger.io/specification/#schema-object
SubschemasDiff is a combination of three diffs:

 1. Diff of referenced schemas: subschemas under AllOf, AnyOf or OneOf defined as references to schemas under components/schemas
    - schemas with the same $ref across base and revision are compared to each other and based on the result are considered as modified or unmodified
    - other schemas are considered added/deleted

 2. Diff of inline schemas: subschemas defined directly under AllOf, AnyOf or OneOf, without a reference to components/schemas
    Unlike referenced schemas, inline schemas cannot be matched by a unique name and are therefor compared by their content.
    - syntactically identical schemas across base and revision are considered unmodified
    - schemas with the same title across base and revision are compared to each other and based on the result are considered as modified or unmodified
    - remaining untitled schemas with the same validation contract are compared to each other and considered modified
    - remaining untitled schemas are paired, each with the one it differs from in the fewest keywords, and considered modified
    - other schemas are considered added/deleted

 3. Reconciliation of inline/$ref refactors (AnyOf and OneOf only, when Config.MatchInlineRefs is true):
    after passes 1 and 2, any unmatched Added/Deleted pair that crosses the inline/$ref boundary and is validation-equivalent (annotation-only differences ignored) is paired and removed from Added and Deleted. Matching is pair-based: each Deleted matches at most one Added.
*/
type SubschemasDiff struct {
	Added    Subschemas         `json:"added,omitempty" yaml:"added,omitempty"`
	Deleted  Subschemas         `json:"deleted,omitempty" yaml:"deleted,omitempty"`
	Modified ModifiedSubschemas `json:"modified,omitempty" yaml:"modified,omitempty"`

	// In a node of the schema diff graph, passes 2 and 3 are still pending
	// (unroller.subschemas runs them, since they compare pairs whose diff can
	// depend on the path) and base and revision are the lists they compare.
	pending        bool
	base, revision openapi3.SchemaRefs
}

// NewSubschemasDiff creates a new SubschemasDiff
func NewSubschemasDiff() *SubschemasDiff {
	return &SubschemasDiff{
		Added:    Subschemas{},
		Deleted:  Subschemas{},
		Modified: ModifiedSubschemas{},
	}
}

func (diff *SubschemasDiff) appendAdded(index int, schemaRef *openapi3.SchemaRef, title string) {
	diff.Added = append(diff.Added,
		Subschema{
			Index:     index,
			Component: getComponentName(schemaRef),
			Title:     title,
		},
	)
}

func (diff *SubschemasDiff) appendDeleted(index int, schemaRef *openapi3.SchemaRef, title string) {
	diff.Deleted = append(diff.Deleted,
		Subschema{
			Index:     index,
			Component: getComponentName(schemaRef),
			Title:     title,
		},
	)
}

func (diff *SubschemasDiff) appendModified(config *Config, state *state, schemaRef1, schemaRef2 *openapi3.SchemaRef, index1, index2 int) error {
	var err error
	diff.Modified, err = diff.Modified.addSchemaDiff(config, state, schemaRef1, schemaRef2, index1, index2)
	if err != nil {
		return err
	}
	return nil
}

func getComponentName(schemaRef *openapi3.SchemaRef) string {
	return schemaRef.Ref[strings.LastIndex(schemaRef.Ref, "/")+1:]
}

// Empty indicates whether a change was found in this element
func (diff *SubschemasDiff) Empty() bool {
	if diff == nil {
		return true
	}

	return len(diff.Added) == 0 &&
		len(diff.Deleted) == 0 &&
		len(diff.Modified) == 0
}

func getSubschemasDiff(config *Config, state *state, schemaRefs1, schemaRefs2 openapi3.SchemaRefs) (*SubschemasDiff, error) {

	if len(schemaRefs1) == 0 && len(schemaRefs2) == 0 {
		return nil, nil
	}

	diff, err := getSubschemasRefDiff(config, state, schemaRefs1, schemaRefs2)
	if err != nil {
		return nil, err
	}
	diff.pending = true
	diff.base = schemaRefs1
	diff.revision = schemaRefs2
	return diff, nil
}

func (diff *SubschemasDiff) combine(other SubschemasDiff) *SubschemasDiff {

	return &SubschemasDiff{
		Added:    append(diff.Added, other.Added...),
		Deleted:  append(diff.Deleted, other.Deleted...),
		Modified: append(diff.Modified, other.Modified...),
	}
}

// reconcileInlineRefRefactors pairs unmatched Added and Deleted entries that
// cross the inline/$ref boundary and are validation-equivalent under the
// caller's config, and reports each pair as one modified subschema instead of
// a removal and an addition. Each Deleted matches at most one Added
// (first-fit), so a standalone addition that happens to duplicate an existing
// still-present branch is preserved.
//
// The pair's own diff is kept, so an annotation the refactor changed along the
// way, a title the tool gave the new component for instance, is still
// reported. A pair whose annotations are identical has no diff and is reported
// as nothing at all.
//
// Gated on config.MatchInlineRefs; default true.
func reconcileInlineRefRefactors(u *unroller, combined *SubschemasDiff, schemaRefs1, schemaRefs2 openapi3.SchemaRefs) *SubschemasDiff {
	if !u.config.MatchInlineRefs {
		return combined
	}
	if combined.Empty() {
		return combined
	}

	matchedAdded := map[int]bool{}
	matchedDeleted := map[int]bool{}
	paired := ModifiedSubschemas{}

	for di, deletedSubschema := range combined.Deleted {
		// Defensive: Subschema.Index is set from a walk over schemaRefs1 by the
		// earlier passes, so out-of-range is an upstream invariant violation.
		// Skip rather than panic; the entry stays in combined unchanged.
		if deletedSubschema.Index < 0 || deletedSubschema.Index >= len(schemaRefs1) {
			continue
		}
		deletedRef := schemaRefs1[deletedSubschema.Index]

		for ai, addedSubschema := range combined.Added {
			if matchedAdded[ai] {
				continue
			}
			// Same defensive guard against an upstream invariant violation,
			// this time for the revision-side index.
			if addedSubschema.Index < 0 || addedSubschema.Index >= len(schemaRefs2) {
				continue
			}
			addedRef := schemaRefs2[addedSubschema.Index]

			// Skip inline-to-inline and $ref-to-$ref pairs because the earlier
			// passes already tried byte-identity (inline) and ref-name match
			// ($ref), and failed for substantive reasons. A rename like
			// UserRoleV1 -> UserRole is still a change the user wants to see.
			if !isInlineRefactorBoundary(deletedRef, addedRef) {
				continue
			}
			if !u.equivalent(deletedRef, addedRef) {
				continue
			}

			var err error
			paired, err = paired.addUnrolled(u, deletedRef, addedRef, deletedSubschema.Index, addedSubschema.Index)
			if err != nil {
				u.fail(err)
				return combined
			}

			matchedAdded[ai] = true
			matchedDeleted[di] = true
			break
		}
	}

	if len(matchedAdded) == 0 {
		return combined
	}

	result := &SubschemasDiff{
		Added:    make(Subschemas, 0, len(combined.Added)-len(matchedAdded)),
		Deleted:  make(Subschemas, 0, len(combined.Deleted)-len(matchedDeleted)),
		Modified: append(combined.Modified, paired...),
	}
	for ai, addedSubschema := range combined.Added {
		if matchedAdded[ai] {
			continue
		}
		result.Added = append(result.Added, addedSubschema)
	}
	for di, deletedSubschema := range combined.Deleted {
		if matchedDeleted[di] {
			continue
		}
		result.Deleted = append(result.Deleted, deletedSubschema)
	}

	return result
}

// isInlineRefactorBoundary reports whether the two refs sit on opposite sides
// of the inline/$ref boundary. An inline-to-inline edit (or $ref-to-$ref
// rename) is intentionally out of scope: only the cross-boundary refactor is
// recognised as form-only.
func isInlineRefactorBoundary(schemaRef1, schemaRef2 *openapi3.SchemaRef) bool {
	if schemaRef1 == nil || schemaRef2 == nil {
		return false
	}
	return (schemaRef1.Ref == "") != (schemaRef2.Ref == "")
}

type schemaRefsFilter func(schemaRef *openapi3.SchemaRef) bool

// getSubschemasRefDiff compares subschemas by $ref name
func getSubschemasRefDiff(config *Config, state *state, schemaRefs1, schemaRefs2 openapi3.SchemaRefs) (*SubschemasDiff, error) {

	result := NewSubschemasDiff()

	refMap2 := toRefMap(schemaRefs2, isSchemaRef)
	for index1, schemaRef1 := range schemaRefs1 {
		if !isSchemaRef(schemaRef1) {
			continue
		}
		if schemaRef2, index2, found := refMap2.pop(schemaRef1.Ref); found {
			if err := result.appendModified(config, state, schemaRef1, schemaRef2, index1, index2); err != nil {
				return result, err
			}
			continue
		}
		result.appendDeleted(index1, schemaRef1, "")
	}

	refMap1 := toRefMap(schemaRefs1, isSchemaRef)
	for index2, schemaRef2 := range schemaRefs2 {
		if !isSchemaRef(schemaRef2) {
			continue
		}
		if _, _, found := refMap1.pop(schemaRef2.Ref); !found {
			result.appendAdded(index2, schemaRef2, "")
		}
	}
	return result, nil
}

// getSubschemasInlineDiff compares inline subschemas
func getSubschemasInlineDiff(u *unroller, schemaRefs1, schemaRefs2 openapi3.SchemaRefs) (SubschemasDiff, error) {

	// find schemas in revision that have no matching schema in the base
	addedIdx, err := getNonContainedInlineSchemas(u, schemaRefs2, schemaRefs1, true)
	if err != nil {
		return SubschemasDiff{}, err
	}

	// find schemas in base that have no matching schema in the revision
	deletedIdx, err := getNonContainedInlineSchemas(u, schemaRefs1, schemaRefs2, false)
	if err != nil {
		return SubschemasDiff{}, err
	}

	// match schemas by title
	addedIdx, deletedIdx, modifiedSchemas, err := compareByTitle(u, addedIdx, deletedIdx, schemaRefs1, schemaRefs2)
	if err != nil {
		return SubschemasDiff{}, err
	}

	// match schemas by validation contract
	addedIdx, deletedIdx, equivalentSchemas, err := compareByValidationContract(u, addedIdx, deletedIdx, schemaRefs1, schemaRefs2)
	if err != nil {
		return SubschemasDiff{}, err
	}
	modifiedSchemas = append(modifiedSchemas, equivalentSchemas...)

	// pair the edited schemas that remain
	addedIdx, deletedIdx, editedSchemas, err := compareByFewestChanges(u, addedIdx, deletedIdx, schemaRefs1, schemaRefs2)
	if err != nil {
		return SubschemasDiff{}, err
	}
	modifiedSchemas = append(modifiedSchemas, editedSchemas...)

	return SubschemasDiff{
		Added:    getSubschemas(addedIdx, schemaRefs2),
		Deleted:  getSubschemas(deletedIdx, schemaRefs1),
		Modified: modifiedSchemas,
	}, nil
}

// compareByValidationContract pairs an untitled schema on each side when the
// two have the same validation contract, so a pair differing only in
// annotations is reported as one modified subschema rather than as a removal
// and an addition. The pair's own diff is kept, so a description edit inside a
// branch is still reported, in place.
//
// Titled schemas are skipped: compareByTitle was already offered every such
// pair, and there a title is the schema's identity, so a changed title is a
// change rather than an annotation to look past.
//
// Each schema pairs at most once, first fit, so a branch that was genuinely
// added alongside an edited one stays added.
func compareByValidationContract(u *unroller, addedIdx, deletedIdx []int, schemaRefs1, schemaRefs2 openapi3.SchemaRefs) ([]int, []int, ModifiedSubschemas, error) {
	addedMatched := map[int]int{}
	deletedMatched := map[int]int{}
	modifiedSchemas := ModifiedSubschemas{}

	for _, addedId := range addedIdx {
		for _, deletedId := range deletedIdx {
			if _, found := deletedMatched[deletedId]; found {
				continue
			}
			if schemaValue(schemaRefs1[deletedId]).Title != "" || schemaValue(schemaRefs2[addedId]).Title != "" {
				continue
			}
			if !u.equivalent(schemaRefs1[deletedId], schemaRefs2[addedId]) {
				continue
			}

			var err error
			modifiedSchemas, err = modifiedSchemas.addUnrolled(u, schemaRefs1[deletedId], schemaRefs2[addedId], deletedId, addedId)
			if err != nil {
				return nil, nil, nil, err
			}
			addedMatched[addedId] = deletedId
			deletedMatched[deletedId] = addedId
			break
		}
	}

	return deleteMatched(addedIdx, addedMatched), deleteMatched(deletedIdx, deletedMatched), modifiedSchemas, nil
}

// editedPair is an untitled schema from each side and the diff between them.
type editedPair struct {
	deletedId, addedId int
	diff               *SchemaDiff
	typeChanged        bool // whether the two schemas have no type in common
	changes            int  // the number of keywords the diff changes
}

// compareByFewestChanges pairs the untitled schemas that the earlier passes
// left on both sides, so that an edited schema is reported as modified rather
// than as a removal and an addition. An inline schema has no name to match it
// by, so each schema is paired with the one closest to it: one it shares a
// type with before one of another type, then the one it differs from in the
// fewest keywords, then the first one written. A side with more schemas than the other keeps the rest as added or
// deleted.
//
// Titled schemas are skipped, as in compareByValidationContract.
func compareByFewestChanges(u *unroller, addedIdx, deletedIdx []int, schemaRefs1, schemaRefs2 openapi3.SchemaRefs) ([]int, []int, ModifiedSubschemas, error) {
	pairs := []editedPair{}
	for _, deletedId := range deletedIdx {
		if schemaValue(schemaRefs1[deletedId]).Title != "" {
			continue
		}
		for _, addedId := range addedIdx {
			if schemaValue(schemaRefs2[addedId]).Title != "" {
				continue
			}
			diff, err := u.diff(schemaRefs1[deletedId], schemaRefs2[addedId])
			if err != nil {
				return nil, nil, nil, err
			}
			pairs = append(pairs, editedPair{
				deletedId:   deletedId,
				addedId:     addedId,
				diff:        diff,
				typeChanged: !shareType(schemaRefs1[deletedId], schemaRefs2[addedId]),
				changes:     diff.changedKeywords(),
			})
		}
	}
	// stable, so that pairs that are as close stay in the order written
	slices.SortStableFunc(pairs, func(a, b editedPair) int {
		if a.typeChanged != b.typeChanged {
			if b.typeChanged {
				return -1
			}
			return 1
		}
		return cmp.Compare(a.changes, b.changes)
	})

	addedMatched := map[int]int{}
	deletedMatched := map[int]int{}
	modifiedSchemas := ModifiedSubschemas{}
	for _, pair := range pairs {
		if _, found := deletedMatched[pair.deletedId]; found {
			continue
		}
		if _, found := addedMatched[pair.addedId]; found {
			continue
		}
		modifiedSchemas = modifiedSchemas.add(schemaRefs1[pair.deletedId], schemaRefs2[pair.addedId], pair.deletedId, pair.addedId, pair.diff)
		addedMatched[pair.addedId] = pair.deletedId
		deletedMatched[pair.deletedId] = pair.addedId
	}

	return deleteMatched(addedIdx, addedMatched), deleteMatched(deletedIdx, deletedMatched), modifiedSchemas, nil
}

// shareType reports whether the two schemas can describe the same value: one
// of them has no type, or they have a type in common. An integer is a number.
func shareType(schemaRef1, schemaRef2 *openapi3.SchemaRef) bool {
	types1, types2 := schemaValue(schemaRef1).Type.Slice(), schemaValue(schemaRef2).Type.Slice()
	if len(types1) == 0 || len(types2) == 0 {
		return true
	}
	return slices.ContainsFunc(types1, func(type1 string) bool {
		return slices.ContainsFunc(types2, func(type2 string) bool {
			return type1 == type2 || isNumeric(type1) && isNumeric(type2)
		})
	})
}

func isNumeric(schemaType string) bool {
	return schemaType == openapi3.TypeInteger || schemaType == openapi3.TypeNumber
}

func compareByTitle(u *unroller, addedIdx, deletedIdx []int, schemaRefs1, schemaRefs2 openapi3.SchemaRefs) ([]int, []int, ModifiedSubschemas, error) {

	addedMatched, deletedMatched := matchByTitle(addedIdx, deletedIdx, schemaRefs1, schemaRefs2)

	modifiedSchemas := ModifiedSubschemas{}
	for _, addedId := range addedIdx {
		deletedId, found := addedMatched[addedId]
		if !found {
			continue
		}

		var err error
		modifiedSchemas, err = modifiedSchemas.addUnrolled(u, schemaRefs1[deletedId], schemaRefs2[addedId], deletedId, addedId)
		if err != nil {
			return nil, nil, nil, err
		}
	}

	return deleteMatched(addedIdx, addedMatched), deleteMatched(deletedIdx, deletedMatched), modifiedSchemas, nil
}

func deleteMatched(idx []int, addedMatched map[int]int) []int {
	addedIdxRemaining := []int{}
	for _, addedId := range idx {
		if _, found := addedMatched[addedId]; !found {
			addedIdxRemaining = append(addedIdxRemaining, addedId)
		}
	}
	return addedIdxRemaining
}

func matchByTitle(addedIdx, deletedIdx []int, schemaRefs1, schemaRefs2 openapi3.SchemaRefs) (map[int]int, map[int]int) {

	addedMatched := map[int]int{}
	deletedMatched := map[int]int{}

	matchedTitles := utils.StringSet{}
	matchedTitles.Add("") // empty title is not allowed

	for _, addedId := range addedIdx {
		title := schemaValue(schemaRefs2[addedId]).Title
		if matchedTitles.Contains(title) {
			// title already matched, skip
			continue
		}
		for _, deletedId := range deletedIdx {
			if title == schemaValue(schemaRefs1[deletedId]).Title {
				addedMatched[addedId] = deletedId
				deletedMatched[deletedId] = addedId
				matchedTitles.Add(title)
				break
			}
		}
	}

	return addedMatched, deletedMatched
}

// getNonContainedInlineSchemas returns the indexes of the inline schemas of
// schemaRefs1 that have no identical schema in schemaRefs2. reversed says
// that schemaRefs1 is the revision side, so that every pair is compared as
// base against revision (see unroller.diff).
func getNonContainedInlineSchemas(u *unroller, schemaRefs1, schemaRefs2 openapi3.SchemaRefs, reversed bool) ([]int, error) {

	notContainedIdx := []int{}
	matched := map[int]struct{}{}

	for index1, schemaRef1 := range schemaRefs1 {
		if !isSchemaInline(schemaRef1) {
			continue
		}

		if found, index2, err := findIndenticalSchema(u, schemaRef1, schemaRefs2, matched, isSchemaInline, reversed); err != nil {
			return nil, err
		} else if !found {
			notContainedIdx = append(notContainedIdx, index1)
		} else {
			matched[index2] = struct{}{}
		}
	}
	return notContainedIdx, nil
}

func findIndenticalSchema(u *unroller, schemaRef1 *openapi3.SchemaRef, schemasRefs2 openapi3.SchemaRefs, matched map[int]struct{}, filter schemaRefsFilter, reversed bool) (bool, int, error) {
	for index2, schemaRef2 := range schemasRefs2 {
		// Restrict candidates to those matching the filter. schemaRef1 is
		// the caller's already-filtered source; only the candidate side
		// needs filtering here.
		if !filter(schemaRef2) {
			continue
		}
		if alreadyMatched(index2, matched) {
			continue
		}

		base, revision := schemaRef1, schemaRef2
		if reversed {
			base, revision = schemaRef2, schemaRef1
		}
		if identical, err := u.identical(base, revision); err != nil {
			return false, 0, err
		} else if identical {
			return true, index2, nil
		}
	}

	return false, 0, nil
}

func alreadyMatched(index int, matched map[int]struct{}) bool {
	_, found := matched[index]
	return found
}

func isSchemaInline(schemaRef *openapi3.SchemaRef) bool {
	if schemaRef == nil {
		return false
	}
	return schemaRef.Ref == ""
}

func isSchemaRef(schemaRef *openapi3.SchemaRef) bool {
	if schemaRef == nil {
		return false
	}
	return schemaRef.Ref != ""
}
