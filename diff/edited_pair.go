package diff

import (
	"cmp"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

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
