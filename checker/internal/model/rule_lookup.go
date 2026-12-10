package model

import "github.com/oasdiff/oasdiff/checker/rules"

// ruleLookup returns the rule of a change id. The rules are registered with
// the checks that report them, in a package this one cannot import, so that
// package sets the lookup.
var ruleLookup = func(id string) (rules.Rule, bool) { return rules.Rule{}, false }

// SetRuleLookup sets the function that returns the rule of a change id.
func SetRuleLookup(lookup func(id string) (rules.Rule, bool)) {
	ruleLookup = lookup
}
