package security

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
)

// AnonymousAccess records whether an operation accepts unauthenticated
// requests before and after the change.
type AnonymousAccess struct {
	known bool
	// Base is set when the base accepted unauthenticated requests.
	Base     bool
	revision bool
}

// DeclaredAnonymousAccess reads the operation's own security list on both
// sides. It is not known when either side has none.
func DeclaredAnonymousAccess(methodDiff *diff.MethodDiff) AnonymousAccess {
	return AnonymousAccess{
		// An operation without its own list inherits the root list, which is
		// not available here.
		known:    methodDiff.Base.Security != nil && methodDiff.Revision.Security != nil,
		Base:     allowsAnonymous(methodDiff.Base.Security),
		revision: allowsAnonymous(methodDiff.Revision.Security),
	}
}

// EffectiveAnonymousAccess reads the security lists that apply to an
// operation on both sides, its own or the root list.
func EffectiveAnonymousAccess(base, revision *openapi3.SecurityRequirements) AnonymousAccess {
	return AnonymousAccess{
		known:    true,
		Base:     allowsAnonymous(base),
		revision: allowsAnonymous(revision),
	}
}

// Changed reports whether anonymous access was added or removed.
func (access AnonymousAccess) Changed() bool {
	return access.known && access.Base != access.revision
}

// RevisionAcceptsAll reports whether the revision accepts unauthenticated
// requests. It then accepts every request, so nothing removed from its
// requirements can reject a client.
func (access AnonymousAccess) RevisionAcceptsAll() bool {
	return access.known && access.revision
}

// allowsAnonymous reports whether a security list accepts a request without
// credentials: an empty list requires nothing, and an empty alternative (`{}`)
// is satisfied by any request.
func allowsAnonymous(securityRequirements *openapi3.SecurityRequirements) bool {
	if securityRequirements == nil || len(*securityRequirements) == 0 {
		return true
	}
	for _, securityRequirement := range *securityRequirements {
		if len(securityRequirement) == 0 {
			return true
		}
	}
	return false
}
