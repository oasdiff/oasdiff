package diff

import "github.com/getkin/kin-openapi/openapi3"

// Comparison is the result of comparing a base with a revision: the changes,
// and what the checks need to know about the two sides whether or not
// anything changed.
type Comparison struct {
	*Diff // the changes, nil when there are none

	// BaseInfo and RevisionInfo are the info object of each spec, for the
	// checks that judge it against the changes (see the versioning policy in
	// checker). A composed comparison leaves them unset.
	BaseInfo     *openapi3.Info `json:"-" yaml:"-"`
	RevisionInfo *openapi3.Info `json:"-" yaml:"-"`

	// BaseOpenAPI and RevisionOpenAPI are the openapi version of each spec,
	// for the checks whose verdict depends on it. Set like BaseInfo.
	BaseOpenAPI     string `json:"-" yaml:"-"`
	RevisionOpenAPI string `json:"-" yaml:"-"`

	// SecurityContext is the security that each operation is subject to.
	SecurityContext *SecurityContext `json:"-" yaml:"-"`

	// ParametersContext is the parameters that each operation takes, its own
	// and those of its path item.
	ParametersContext *ParametersContext `json:"-" yaml:"-"`
}

// newComparison returns a comparison that found the changes of diff.
func newComparison(diff *Diff) *Comparison {
	if diff.Empty() {
		return &Comparison{}
	}
	return &Comparison{Diff: diff}
}

// setContexts sets the operations present in both sides, and the parameters
// that each of them takes.
//
// It runs after the diff, which filters the merged paths and webhooks in
// place, so the operations excluded by the path and extension filters are
// left out.
func (comparison *Comparison) setContexts(config *Config, state *state, base, revision *mergedSpecs) error {
	paths := matchPaths(config, base.paths, revision.paths).pairs
	webhooks := getWebhookPairs(base.webhooks, revision.webhooks)
	specsOf := mergedSpecsOf(base, revision)

	comparison.SecurityContext = &SecurityContext{Operations: getAllOperationPairs(paths, webhooks, specsOf)}
	var err error
	comparison.ParametersContext, err = getParametersContext(config, state, paths, webhooks, specsOf)
	return err
}
