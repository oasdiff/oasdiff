package checker

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/security"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	APISecurityRemovedCheckId       = "api-security-removed"
	APISecurityAddedCheckId         = "api-security-added"
	APISecurityScopeAddedId         = "api-security-scope-added"
	APISecurityScopeRemovedId       = "api-security-scope-removed"
	APIGlobalSecurityRemovedCheckId = "api-global-security-removed"
	APIGlobalSecurityAddedCheckId   = "api-global-security-added"
	APIGlobalSecurityScopeAddedId   = "api-global-security-scope-added"
	APIGlobalSecurityScopeRemovedId = "api-global-security-scope-removed"

	APISecurityAnonymousAccessRemovedId = "api-security-anonymous-access-removed"
	APISecurityAnonymousAccessAddedId   = "api-security-anonymous-access-added"

	APISecurityInheritedCommentId          = "api-security-inherited-comment"
	APIGlobalSecurityNotInheritedCommentId = "api-global-security-not-inherited-comment"
)

// checkGlobalSecurity reports changes to the root list when no operation
// inherits it, since there is then no operation to report them on.
func checkGlobalSecurity(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)
	if diffReport.SecurityDiff == nil {
		return result
	}

	securityContext := diffReport.SecurityContext
	if securityContext != nil && inheritsRootSecurity(securityContext.Operations) {
		return result
	}

	// The document-root "security" field location in each spec; nil when origin
	// tracking is off. Added/scope-added are reported against the revision, the
	// rest against the base, matching the add/remove source convention.
	baseSource := location.SourceFromField(diffReport.SecurityDiff.BaseOrigin, "security")
	revisionSource := location.SourceFromField(diffReport.SecurityDiff.RevisionOrigin, "security")

	// A diff without the security context cannot say whether any operation
	// inherits the list, so the rule's level applies.
	newChange := func(id string, args []any) SecurityChange {
		if securityContext == nil {
			return SecurityChange{Id: id, Level: config.LevelOf(id), Args: args}
		}
		return SecurityChange{Id: id, Level: INFO, Args: args, Comment: APIGlobalSecurityNotInheritedCommentId}
	}

	// An empty alternative changes only anonymous access, which matters only
	// to operations that inherit the list.
	for _, addedSecurity := range diffReport.SecurityDiff.Added {
		if len(addedSecurity.Schemes) == 0 {
			continue
		}
		result = append(result, newChange(APIGlobalSecurityAddedCheckId, []any{addedSecurity.String()}).WithSources(nil, revisionSource))
	}

	for _, removedSecurity := range diffReport.SecurityDiff.Deleted {
		if len(removedSecurity.Schemes) == 0 {
			continue
		}
		result = append(result, newChange(APIGlobalSecurityRemovedCheckId, []any{removedSecurity.String()}).WithSources(baseSource, nil))
	}

	for _, updatedSecurity := range diffReport.SecurityDiff.Modified {
		for securitySchemeName, updatedSecuritySchemeScopes := range updatedSecurity.Scopes {
			for _, addedScope := range updatedSecuritySchemeScopes.Added {
				result = append(result, newChange(APIGlobalSecurityScopeAddedId, []any{addedScope, securitySchemeName}).WithSources(nil, revisionSource))
			}
			for _, deletedScope := range updatedSecuritySchemeScopes.Deleted {
				result = append(result, newChange(APIGlobalSecurityScopeRemovedId, []any{deletedScope, securitySchemeName}).WithSources(baseSource, nil))
			}
		}
	}

	return result
}

func APISecurityUpdatedCheck(diffReport *diff.Diff, config *Config) Changes {
	result := make(Changes, 0)

	result = append(result, checkGlobalSecurity(diffReport, config)...)

	inherited, handled := checkInheritedSecurity(diffReport, config)
	result = append(result, inherited...)

	diffwalk.WalkModifiedOperations(diffReport, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.SecurityDiff == nil || handled[methodDiff.Revision] {
			return
		}

		baseSource := location.SecuritySource(methodDiff.Base)
		revisionSource := location.SecuritySource(methodDiff.Revision)
		result = append(result, operationSecurityChanges(opInfo, baseSource, revisionSource, methodDiff.Revision.Security, methodDiff.SecurityDiff, security.DeclaredAnonymousAccess(methodDiff), "")...)
	})

	return result
}

// checkInheritedSecurity reports the operations whose security comes, on at
// least one side, from the document-root list. It returns the operations it
// reported on, by their revision side, so the caller skips their own security
// diff, which does not account for the inherited list.
func checkInheritedSecurity(diffReport *diff.Diff, config *Config) (Changes, map[*openapi3.Operation]bool) {
	result := make(Changes, 0)
	handled := map[*openapi3.Operation]bool{}

	securityContext := diffReport.SecurityContext
	if securityContext == nil {
		return result, handled
	}

	for _, pair := range securityContext.Operations {
		if pair.Base.Security != nil && pair.Revision.Security != nil {
			continue
		}

		baseSecurity := effectiveSecurity(pair.Base, &pair.BaseRootSecurity)
		revisionSecurity := effectiveSecurity(pair.Revision, &pair.RevisionRootSecurity)
		access := security.EffectiveAnonymousAccess(baseSecurity, revisionSecurity)

		comment := ""
		rootChanged := true
		if pair.Base.Security == nil && pair.Revision.Security == nil {
			// Any finding here comes from a change to the inherited list.
			comment = APISecurityInheritedCommentId
		} else {
			rootChanged = diff.GetSecurityRequirementsDiff(&pair.BaseRootSecurity, &pair.RevisionRootSecurity) != nil
		}

		handled[pair.Revision] = true
		opInfo := diffwalk.NewModifiedOpInfo(config, pair, pair.Method, pair.Path, pair.Webhook)
		baseSource := inheritedSecuritySource(pair.Base, pair.BaseRootOrigin, rootChanged)
		revisionSource := inheritedSecuritySource(pair.Revision, pair.RevisionRootOrigin, rootChanged)
		securityDiff := diff.GetSecurityRequirementsDiff(baseSecurity, revisionSecurity)
		result = append(result, operationSecurityChanges(opInfo, baseSource, revisionSource, revisionSecurity, securityDiff, access, comment)...)
	}

	return result, handled
}

func inheritsRootSecurity(operations []diff.OperationPair) bool {
	return slices.ContainsFunc(operations, func(pair diff.OperationPair) bool {
		return pair.Base.Security == nil && pair.Revision.Security == nil
	})
}

// inheritedSecuritySource points at the changed root list if the operation
// inherits it, and otherwise at the operation.
func inheritedSecuritySource(operation *openapi3.Operation, rootOrigin *openapi3.Origin, rootChanged bool) *Source {
	if operation.Security != nil || !rootChanged {
		return location.SecuritySource(operation)
	}
	return location.SourceFromField(rootOrigin, "security")
}

func effectiveSecurity(operation *openapi3.Operation, global *openapi3.SecurityRequirements) *openapi3.SecurityRequirements {
	if operation.Security != nil {
		return operation.Security
	}
	return global
}

func operationSecurityChanges(opInfo diffwalk.OpInfo, baseSource, revisionSource *Source, revisionSecurity *openapi3.SecurityRequirements, securityDiff *diff.SecurityRequirementsDiff, access security.AnonymousAccess, comment string) Changes {
	result := make(Changes, 0)

	// The change in anonymous access accounts for every alternative and scope
	// that changed with it.
	if access.Changed() {
		if access.Base {
			return append(result, opInfo.NewChange(APISecurityAnonymousAccessRemovedId, []any{security.Alternatives(*revisionSecurity)}, comment).WithSources(baseSource, revisionSource))
		}
		return append(result, opInfo.NewChange(APISecurityAnonymousAccessAddedId, nil, comment).WithSources(baseSource, revisionSource))
	}

	if securityDiff == nil {
		return result
	}

	// An empty alternative that leaves anonymous access unchanged changes nothing.
	for _, addedSecurity := range securityDiff.Added {
		if len(addedSecurity.Schemes) == 0 {
			continue
		}
		result = append(result, opInfo.NewChange(
			APISecurityAddedCheckId,
			[]any{addedSecurity.String()},
			comment,
		).WithSources(nil, revisionSource))
	}

	if !access.RevisionAcceptsAll() {
		for _, deletedSecurity := range securityDiff.Deleted {
			if len(deletedSecurity.Schemes) == 0 {
				continue
			}
			result = append(result, opInfo.NewChange(
				APISecurityRemovedCheckId,
				[]any{deletedSecurity.String()},
				comment,
			).WithSources(baseSource, nil))
		}
	}

	for _, updatedSecurity := range securityDiff.Modified {
		for securitySchemeName, updatedSecuritySchemeScopes := range updatedSecurity.Scopes {
			if !access.RevisionAcceptsAll() {
				for _, addedScope := range updatedSecuritySchemeScopes.Added {
					result = append(result, opInfo.NewChange(
						APISecurityScopeAddedId,
						[]any{addedScope, securitySchemeName},
						comment,
					).WithSources(nil, revisionSource))
				}
			}
			for _, deletedScope := range updatedSecuritySchemeScopes.Deleted {
				result = append(result, opInfo.NewChange(
					APISecurityScopeRemovedId,
					[]any{deletedScope, securitySchemeName},
					comment,
				).WithSources(baseSource, nil))
			}
		}
	}

	return result
}
