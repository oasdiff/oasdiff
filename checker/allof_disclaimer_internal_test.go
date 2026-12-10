package checker

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// The all-of-not-flattened disclaimer says a sibling branch may still
// guarantee what this one dropped, so it belongs only on a removed branch
// that constrained something. Driven off the rule set, so a new *-all-of-*
// id is covered here the day it is added.
func TestAllOfDisclaimerOnRemovedBranchesOnly(t *testing.T) {
	var ids []string
	for _, rule := range GetAllRules() {
		if strings.Contains(rule.Id, "-all-of-") {
			ids = append(ids, rule.Id)
		}
	}
	require.Len(t, ids, 16)

	for _, id := range ids {
		got := ApiChange{Id: id}.WithRule(rulesById()[id]).WithAllOfDisclaimers(true, nil).Disclaimers
		if strings.HasSuffix(id, "-all-of-removed") {
			require.Equal(t, []Disclaimer{DisclaimerAllOfNotFlattened}, got, id)
		} else {
			require.Empty(t, got, id)
		}
	}
}

// The exemption is derived from each rule's location claims and effect. No
// rule outside the allOf ids may be exempt: a mistaken claim would otherwise
// drop the disclaimer from that rule's changes.
func TestExemptFromAllOfDisclaimerOnAllOfRulesOnly(t *testing.T) {
	exempt := 0
	for _, rule := range GetAllRules() {
		if len(ApiChange{Id: rule.Id}.WithRule(&rule.Rule).WithAllOfDisclaimers(true, nil).Disclaimers) == 0 {
			require.Contains(t, rule.Id, "-all-of-")
			exempt++
		}
	}
	require.Equal(t, 12, exempt)
}
