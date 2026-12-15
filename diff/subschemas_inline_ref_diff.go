package diff

import "github.com/getkin/kin-openapi/openapi3"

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
