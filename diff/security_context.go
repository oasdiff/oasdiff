package diff

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// SecurityRoot identifies the list an operation inherits and where it was declared.
type SecurityRoot struct {
	Requirements openapi3.SecurityRequirements
	Origin       *openapi3.Origin
}

// SecurityContext carries what a checker needs to work out the security that
// applies to each operation. An operation without its own security list
// inherits the document-root one, so a change to the root list changes
// operations whose own diff is empty, and those operations appear nowhere else
// in the diff.
type SecurityContext struct {
	Base     openapi3.SecurityRequirements
	Revision openapi3.SecurityRequirements

	// Operations holds every operation present in both specs, whether or not
	// it changed: those of paths, matched and filtered the same way as
	// PathsDiff, then those of webhooks.
	Operations []OperationPair

	// Composed specs can have a different root for each operation.
	BaseRoots, RevisionRoots map[*openapi3.Operation]SecurityRoot
}

// Without returns a copy of the context that leaves out the operations remove
// reports. The receiver is not modified.
func (securityContext *SecurityContext) Without(remove func(OperationPair) bool) *SecurityContext {
	if securityContext == nil {
		return nil
	}
	result := *securityContext
	result.Operations = slices.DeleteFunc(slices.Clone(securityContext.Operations), remove)
	return &result
}
