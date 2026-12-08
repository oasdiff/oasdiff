package adjust

import "github.com/oasdiff/oasdiff/checker/rules"

// Guard adds a document state observed at the change's location to its
// rule's own guards: a fact about the document that is sufficient by itself
// to nullify the effect.
type Guard rules.Guard

func (g Guard) adjust(_ rules.Rule, j judgment) judgment {
	return j.withGuard(rules.Guard(g))
}

func (g Guard) commentId(rules.Rule) string {
	return string(g) + "-comment"
}

func (Guard) precedence() precedence {
	return adjustsGuards
}
