package diff

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/utils"
)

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
	addedIdx, deletedIdx, editedSchemas, err := compareBySimilarity(u, addedIdx, deletedIdx, schemaRefs1, schemaRefs2)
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

// compareBySimilarity pairs the untitled schemas that the earlier passes left
// on both sides, so that an edited schema is reported as modified rather than
// as a removal and an addition. An inline schema has no name to match it by,
// so each schema is paired with the one most similar to it (see
// schemaSimilarity), and with the first one written among those as similar.
// A side with more schemas than the other keeps the rest as added or deleted.
//
// Titled schemas are skipped, as in compareByValidationContract.
func compareBySimilarity(u *unroller, addedIdx, deletedIdx []int, schemaRefs1, schemaRefs2 openapi3.SchemaRefs) ([]int, []int, ModifiedSubschemas, error) {
	type candidate struct {
		deletedId, addedId int
		diff               *SchemaDiff
		similarity         schemaSimilarity
	}

	candidates := []candidate{}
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
			candidates = append(candidates, candidate{
				deletedId:  deletedId,
				addedId:    addedId,
				diff:       diff,
				similarity: newSchemaSimilarity(schemaRefs1[deletedId], schemaRefs2[addedId], diff),
			})
		}
	}
	// stable, so that pairs that are as similar stay in the order written
	slices.SortStableFunc(candidates, func(a, b candidate) int { return a.similarity.compare(b.similarity) })

	addedMatched := map[int]int{}
	deletedMatched := map[int]int{}
	modifiedSchemas := ModifiedSubschemas{}
	for _, pair := range candidates {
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
