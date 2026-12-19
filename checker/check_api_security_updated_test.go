package checker_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

// No security requirement means anonymous access, so the first requirement
// narrows access and removing the last one widens it. Each fixture has a
// /pets operation that varies and a /health operation that always declares
// `security: []`, so it never inherits the global requirement.
func TestAPISecurityAnonymousAccess(t *testing.T) {
	tests := []struct {
		name     string
		base     string
		revision string
		want     []securityFinding
	}{
		{
			name: "operation secured", base: "none", revision: "op_api_key",
			want: []securityFinding{
				{checker.APISecurityAnonymousAccessRemovedId, checker.ERR, "/pets"},
			},
		},
		{
			name: "operation made anonymous", base: "op_api_key", revision: "none",
			want: []securityFinding{
				{checker.APISecurityAnonymousAccessAddedId, checker.INFO, "/pets"},
			},
		},
		{
			name: "global security added to anonymous api", base: "none", revision: "global_api_key",
			want: []securityFinding{
				{checker.APISecurityAnonymousAccessRemovedId, checker.ERR, "/pets"},
			},
		},
		{
			name: "global security removed", base: "global_api_key", revision: "none",
			want: []securityFinding{
				{checker.APISecurityAnonymousAccessAddedId, checker.INFO, "/pets"},
			},
		},
		{
			name: "operation overrides global security with an empty list", base: "global_api_key", revision: "global_api_key_op_anonymous",
			want: []securityFinding{
				{checker.APISecurityAnonymousAccessAddedId, checker.INFO, "/pets"},
			},
		},
		{
			name: "operation drops its empty list and inherits global security", base: "global_api_key_op_anonymous", revision: "global_api_key",
			want: []securityFinding{
				{checker.APISecurityAnonymousAccessRemovedId, checker.ERR, "/pets"},
			},
		},
		{
			name: "explicit anonymous alternative removed", base: "op_api_key_or_anonymous", revision: "op_api_key",
			want: []securityFinding{
				{checker.APISecurityAnonymousAccessRemovedId, checker.ERR, "/pets"},
			},
		},
		{
			name: "explicit anonymous alternative added", base: "op_api_key", revision: "op_api_key_or_anonymous",
			want: []securityFinding{
				{checker.APISecurityAnonymousAccessAddedId, checker.INFO, "/pets"},
			},
		},
		{
			name: "operation replaces inherited global security with its own", base: "global_api_key", revision: "global_api_key_op_bearer",
			want: []securityFinding{
				{checker.APISecurityRemovedCheckId, checker.ERR, "/pets"},
				{checker.APISecurityAddedCheckId, checker.INFO, "/pets"},
			},
		},
		{
			name: "global security added while every operation has its own", base: "op_api_key", revision: "global_api_key_op_api_key",
			want: []securityFinding{
				{checker.APIGlobalSecurityAddedCheckId, checker.INFO, ""},
			},
		},
		{
			name: "global security added while every operation declares an empty list", base: "op_anonymous", revision: "global_api_key_op_anonymous",
			want: []securityFinding{
				{checker.APIGlobalSecurityAddedCheckId, checker.INFO, ""},
			},
		},
		{
			name: "global security added while the operation gets its own", base: "none", revision: "global_api_key_op_bearer",
			want: []securityFinding{
				{checker.APISecurityAnonymousAccessRemovedId, checker.ERR, "/pets"},
				{checker.APIGlobalSecurityAddedCheckId, checker.INFO, ""},
			},
		},
		{
			name: "empty list declared where there was nothing to inherit", base: "none", revision: "op_anonymous",
			want: []securityFinding{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.ElementsMatch(t, tc.want, securityFindings(t, tc.base, tc.revision))
		})
		// The reverse change reports the opposite of each finding, so a
		// finding with no counterpart in one direction fails here.
		t.Run(tc.name+" reversed", func(t *testing.T) {
			want := []string{}
			for _, finding := range tc.want {
				want = append(want, oppositeSecurityId[finding.Id])
			}
			require.ElementsMatch(t, want, securityFindingIds(t, tc.revision, tc.base))
		})
	}
}

var oppositeSecurityId = map[string]string{
	checker.APISecurityAddedCheckId:             checker.APISecurityRemovedCheckId,
	checker.APISecurityRemovedCheckId:           checker.APISecurityAddedCheckId,
	checker.APIGlobalSecurityAddedCheckId:       checker.APIGlobalSecurityRemovedCheckId,
	checker.APIGlobalSecurityRemovedCheckId:     checker.APIGlobalSecurityAddedCheckId,
	checker.APISecurityAnonymousAccessAddedId:   checker.APISecurityAnonymousAccessRemovedId,
	checker.APISecurityAnonymousAccessRemovedId: checker.APISecurityAnonymousAccessAddedId,
}

// An operation below the stability threshold is out of scope even when only
// the security it inherits shows the change.
func TestAPISecurityAnonymousAccessStability(t *testing.T) {
	require.Empty(t, securityFindings(t, "alpha_global_api_key", "alpha_global_api_key_op_anonymous"))
	require.Equal(t, []securityFinding{
		{checker.APISecurityAnonymousAccessAddedId, checker.INFO, "/pets"},
	}, securityFindings(t, "alpha_global_api_key", "alpha_global_api_key_op_anonymous", checker.WithStabilityLevel(checker.StabilityAlpha)))
}

func TestAPIInheritedSecurityAnonymousAccessStability(t *testing.T) {
	require.NotContains(t, securityFindingIds(t, "alpha_global_api_key", "alpha_global_anonymous"), checker.APISecurityAnonymousAccessAddedId)
	require.Contains(t, securityFindingIds(t, "alpha_global_api_key", "alpha_global_anonymous", checker.WithStabilityLevel(checker.StabilityAlpha)), checker.APISecurityAnonymousAccessAddedId)
}

func TestAPISecurityAnonymousAccessText(t *testing.T) {
	l := checker.NewDefaultLocalizer()
	require.Equal(t, "the endpoint no longer allows anonymous access and now only accepts apiKey", l(checker.APISecurityAnonymousAccessRemovedId, "apiKey"))
	require.Equal(t, "the endpoint now allows anonymous access", l(checker.APISecurityAnonymousAccessAddedId))
}

// A finding on an operation whose own definition did not change says the
// change came through the root list.
func TestAPISecurityInheritedComment(t *testing.T) {
	anonymous := func(base, revision string) string {
		t.Helper()
		changes := checkChanges(t, checker.APISecurityUpdatedCheck, "../data/checker/api_security_anonymous_"+base+".yaml", "../data/checker/api_security_anonymous_"+revision+".yaml")
		return requireSingleChange(t, changes, checker.APISecurityAnonymousAccessRemovedId).(checker.ApiChange).Comment
	}
	require.Equal(t, checker.APISecurityInheritedCommentId, anonymous("none", "global_api_key"))
	require.Empty(t, anonymous("none", "op_api_key"))
	require.Empty(t, anonymous("global_api_key_op_anonymous", "global_api_key"))
	require.Equal(t, "This endpoint inherits the API's top-level security requirements.", checker.NewDefaultLocalizer()(checker.APISecurityInheritedCommentId))
}

// The same change to a security list gives the same findings whether /pets
// declares the list itself or inherits it from the top level.
func TestAPISecurityListPositions(t *testing.T) {
	lists := map[string]openapi3.SecurityRequirements{
		"none":                 {},
		"api key":              {{"apiKey": {}}},
		"bearer":               {{"bearer": {}}},
		"api key or bearer":    {{"apiKey": {}}, {"bearer": {}}},
		"api key or anyone":    {{"apiKey": {}}, {}},
		"oauth read":           {{"oauth": {"read"}}},
		"oauth read or anyone": {{"oauth": {"read"}}, {}},
		"oauth read write":     {{"oauth": {"read", "write"}}},
	}

	tests := []struct {
		base, revision string
		want           []securityFinding
	}{
		{"api key", "api key or anyone", []securityFinding{
			{checker.APISecurityAnonymousAccessAddedId, checker.INFO, "/pets"},
		}},
		{"api key or anyone", "api key", []securityFinding{
			{checker.APISecurityAnonymousAccessRemovedId, checker.ERR, "/pets"},
		}},
		{"api key", "none", []securityFinding{
			{checker.APISecurityAnonymousAccessAddedId, checker.INFO, "/pets"},
		}},
		{"none", "api key", []securityFinding{
			{checker.APISecurityAnonymousAccessRemovedId, checker.ERR, "/pets"},
		}},
		{"api key", "bearer", []securityFinding{
			{checker.APISecurityRemovedCheckId, checker.ERR, "/pets"},
			{checker.APISecurityAddedCheckId, checker.INFO, "/pets"},
		}},
		{"api key", "api key or bearer", []securityFinding{
			{checker.APISecurityAddedCheckId, checker.INFO, "/pets"},
		}},
		{"api key or bearer", "api key", []securityFinding{
			{checker.APISecurityRemovedCheckId, checker.ERR, "/pets"},
		}},
		{"oauth read", "oauth read write", []securityFinding{
			{checker.APISecurityScopeAddedId, checker.ERR, "/pets"},
		}},
		{"oauth read write", "oauth read", []securityFinding{
			{checker.APISecurityScopeRemovedId, checker.INFO, "/pets"},
		}},
		{"oauth read or anyone", "oauth read write", []securityFinding{
			{checker.APISecurityAnonymousAccessRemovedId, checker.ERR, "/pets"},
		}},
		{"oauth read write", "oauth read or anyone", []securityFinding{
			{checker.APISecurityAnonymousAccessAddedId, checker.INFO, "/pets"},
		}},
	}

	findings := func(t *testing.T, base, revision openapi3.SecurityRequirements, topLevel bool) []securityFinding {
		t.Helper()
		spec := func(security openapi3.SecurityRequirements) *load.SpecInfo {
			s, err := open("../data/checker/api_security_anonymous_none.yaml")
			require.NoError(t, err)
			if topLevel {
				s.Spec.Security = security
			} else {
				s.Spec.Paths.Value("/pets").Get.Security = &security
			}
			return s
		}
		d, err := diff.GetFromSpecInfo(diff.NewConfig(), spec(base), spec(revision))
		require.NoError(t, err)
		result := []securityFinding{}
		for _, change := range checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.APISecurityUpdatedCheck), d, checker.INFO) {
			result = append(result, securityFinding{Id: change.GetId(), Level: change.GetLevel(), Path: change.GetPath()})
		}
		return result
	}

	for _, tc := range tests {
		t.Run(tc.base+" to "+tc.revision, func(t *testing.T) {
			base, revision := lists[tc.base], lists[tc.revision]
			require.ElementsMatch(t, tc.want, findings(t, base, revision, false), "operation")
			require.ElementsMatch(t, tc.want, findings(t, base, revision, true), "top level")
		})
	}
}

type securityFinding struct {
	Id    string
	Level checker.Level
	Path  string
}

// securityFindings runs APISecurityUpdatedCheck over two api_security_anonymous_ fixtures.
func securityFindings(t *testing.T, base, revision string, opts ...checker.Option) []securityFinding {
	t.Helper()
	changes := checkChanges(t, checker.APISecurityUpdatedCheck,
		"../data/checker/api_security_anonymous_"+base+".yaml",
		"../data/checker/api_security_anonymous_"+revision+".yaml",
		opts...)

	result := []securityFinding{}
	for _, change := range changes {
		result = append(result, securityFinding{Id: change.GetId(), Level: change.GetLevel(), Path: change.GetPath()})
	}
	return result
}

func securityFindingIds(t *testing.T, base, revision string, opts ...checker.Option) []string {
	t.Helper()
	result := []string{}
	for _, finding := range securityFindings(t, base, revision, opts...) {
		result = append(result, finding.Id)
	}
	return result
}

func TestComposedSecurityUsesEachOperationsRoot(t *testing.T) {
	spec := func(path string, secured, override, webhook bool) *load.SpecInfo {
		op := &openapi3.Operation{}
		if override {
			op.Security = &openapi3.SecurityRequirements{}
		}
		doc := &openapi3.T{Paths: openapi3.NewPaths()}
		item := &openapi3.PathItem{Get: op}
		if webhook {
			doc.Webhooks = map[string]*openapi3.PathItem{path: item}
		} else {
			doc.Paths.Set(path, item)
		}
		if secured {
			doc.Security = openapi3.SecurityRequirements{{"apiKey": {}}}
		}
		return &load.SpecInfo{Spec: doc, Source: load.NewFileSource("spec.yaml")}
	}
	for _, webhook := range []bool{false, true} {
		side := func(secured bool) []*load.SpecInfo {
			return []*load.SpecInfo{
				spec("/a", secured, false, webhook), spec("/b", true, false, false), spec("/c", secured, true, false),
			}
		}
		d, err := diff.GetPathsDiff(diff.NewConfig(), side(false), side(true))
		require.NoError(t, err)
		require.NotNil(t, d)
		changes := checker.APISecurityUpdatedCheck(d, checker.NewConfig(checker.GetAllChecks()))
		change := requireSingleChange(t, changes, checker.APISecurityAnonymousAccessRemovedId).(checker.ApiChange)
		want := "/a"
		if webhook {
			want = "webhook:/a"
		}
		require.Equal(t, want, change.Path)
		require.Equal(t, checker.APISecurityInheritedCommentId, change.Comment)
		same, err := diff.GetPathsDiff(diff.NewConfig(), side(true), side(true))
		require.NoError(t, err)
		require.Nil(t, same)
	}
}
