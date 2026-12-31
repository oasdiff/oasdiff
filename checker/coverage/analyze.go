package coverage

import (
	"sort"
	"strings"

	"github.com/oasdiff/oasdiff/checker/metaschema"
	"github.com/oasdiff/oasdiff/checker/rules"
)

// Analyze maps every possible edit of an OpenAPI document to what the
// audit decides about it given these rules, sorted by location then action.
func Analyze(ruleset []rules.Rule) []Edit {
	claims := parseClaims(ruleset)

	edits := metaschema.Edits()
	result := make([]Edit, len(edits))
	for i, edit := range edits {
		result[i] = decide(edit, claims)
	}
	return result
}

// claimant is one parsed claim with the check that makes it.
type claimant struct {
	claim metaschema.Claim
	id    string
}

func parseClaims(ruleset []rules.Rule) []claimant {
	var claims []claimant
	for _, rule := range ruleset {
		for _, loc := range rule.Locations {
			claim, err := metaschema.ParseClaim(loc)
			if err != nil {
				// a claim that does not parse covers nothing, so dropping
				// it can only understate coverage, never overstate it
				continue
			}
			claims = append(claims, claimant{claim, rule.Id})
		}
	}
	return claims
}

// decide reports what the audit makes of one edit: the checks that claim
// it, or the reason none are expected.
func decide(edit metaschema.Edit, claims []claimant) Edit {
	row := Edit{
		Location: edit.Location,
		Action:   string(edit.Action),
		Polarity: string(edit.Polarity),
		Checks:   claimingChecks(edit, claims),
	}

	if len(row.Checks) > 0 {
		row.Status = Covered
		return row
	}

	if inPath, ok := webhookEditInPath(edit); ok {
		row = decide(inPath, claims)
		row.Location = edit.Location
		return row
	}

	if inSchema, ok := contentParameterEditInSchema(edit); ok {
		row = decide(inSchema, claims)
		row.Location = edit.Location
		return row
	}

	if reason, ok := metaschema.NonContractReason(edit); ok {
		row.Status = NonContract
		row.Reason = reason
		return row
	}

	if waiver, ok := matchWaiver(edit); ok {
		row.Status = Waived
		row.Category = waiver.Category
		row.Reason = waiver.Reason
		// only an open waiver implies a missing check; the other categories
		// say the edit is handled elsewhere
		if waiver.Category == CategoryOpen {
			row.SuggestedId = suggestId(edit)
		}
		return row
	}

	row.Status = Uncovered
	row.SuggestedId = suggestId(edit)
	return row
}

// claimingChecks returns the ids of the checks whose claims cover the edit.
func claimingChecks(edit metaschema.Edit, claims []claimant) []string {
	var ids []string
	for _, c := range claims {
		if c.claim.Matches(edit) {
			ids = append(ids, c.id)
		}
	}
	sort.Strings(ids)
	return ids
}

// webhookEditInPath returns the same edit in a path, for an edit in a
// webhook. A webhook holds a path item as a path does, and the walkers that
// give the checks their operations go over both, so an edit in a webhook that
// no rule claims by its own location is decided as the edit in a path is.
func webhookEditInPath(edit metaschema.Edit) (metaschema.Edit, bool) {
	rest, ok := strings.CutPrefix(edit.Location, "webhooks.")
	if !ok {
		return edit, false
	}
	edit.Location = "paths." + rest
	return edit, true
}

// contentParameterEditInSchema returns the same edit in the schema of a
// parameter, for an edit in the schema of a parameter that uses content. The
// parameters walker gives the checks the schema of either, so the two are
// decided alike.
func contentParameterEditInSchema(edit metaschema.Edit) (metaschema.Edit, bool) {
	const parameter = "paths.*.*.parameters.*."
	rest, ok := strings.CutPrefix(edit.Location, parameter+"content.*.")
	if !ok || (rest != "schema" && !strings.HasPrefix(rest, "schema.")) {
		return edit, false
	}
	edit.Location = parameter + rest
	return edit, true
}
