package checker_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// URLs that name the same resource under RFC 3986 normalization are not a
// change; anything else is
func TestComponentSecurityURLEquivalence(t *testing.T) {
	tests := []struct {
		from, to string
		same     bool
	}{
		{"https://example.com/.well-known/openid-configuration", "HTTPS://Example.COM/.well-known/openid-configuration", true},
		{"https://example.com/.well-known/openid-configuration", "https://example.com:443/.well-known/openid-configuration", true},
		{"http://example.com/token", "http://example.com:80/token", true},
		{"https://example.com", "https://example.com/", true},
		{"https://example.com/a%2fb", "https://example.com/a%2Fb", true},
		{"https://example.com/~user", "https://example.com/%7Euser", true},
		{"https://[::1]:443/token", "https://[::1]/token", true},
		{"/token", "/token", true},
		{"https://example.com/.well-known/openid-configuration", "https://example.com/.well-known/OpenID-configuration", false},
		{"https://example.com/token", "http://example.com/token", false},
		{"https://example.com/token", "https://example.com:8443/token", false},
		{"https://example.com/token", "https://example.com/token/", false},
		{"https://example.com/token", "https://example.com/token?tenant=a", false},
		{"https://example.com/a/b", "https://example.com/a%2Fb", false},
	}

	for _, tc := range tests {
		t.Run(tc.from+" to "+tc.to, func(t *testing.T) {
			s1, err := open("../data/checker/component_security_wire_fields_base.yaml")
			require.NoError(t, err)
			s2, err := open("../data/checker/component_security_wire_fields_base.yaml")
			require.NoError(t, err)
			s1.Spec.Components.SecuritySchemes["oidc"].Value.OpenIdConnectUrl = tc.from
			s2.Spec.Components.SecuritySchemes["oidc"].Value.OpenIdConnectUrl = tc.to

			d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
			require.NoError(t, err)
			errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.APIComponentsSecurityUpdatedCheck), d, osm, checker.INFO)
			if tc.same {
				require.Empty(t, errs)
			} else {
				requireSingleChange(t, errs, checker.APIComponentsSecurityOpenIdConnectUrlUpdatedId)
			}
		})
	}
}

// every OAuth flow is checked, and each finding names its flow
func TestComponentSecurityOauthFlows(t *testing.T) {
	flow := func() *openapi3.OAuthFlow {
		return &openapi3.OAuthFlow{
			AuthorizationURL: "https://example.com/authorize",
			TokenURL:         "https://example.com/token",
			RefreshURL:       "https://example.com/refresh",
			Scopes:           map[string]string{"read": "read pets"},
		}
	}
	setFlow := func(flows *openapi3.OAuthFlows, name string, f *openapi3.OAuthFlow) {
		switch name {
		case "implicit":
			flows.Implicit = f
		case "password":
			flows.Password = f
		case "clientCredentials":
			flows.ClientCredentials = f
		case "authorizationCode":
			flows.AuthorizationCode = f
		}
	}

	for _, name := range []string{"implicit", "password", "clientCredentials", "authorizationCode"} {
		t.Run(name, func(t *testing.T) {
			s1, err := open("../data/checker/component_security_updated_base.yaml")
			require.NoError(t, err)
			s2, err := open("../data/checker/component_security_updated_base.yaml")
			require.NoError(t, err)
			s1.Spec.Components.SecuritySchemes["petstore_auth"].Value.Flows = &openapi3.OAuthFlows{}
			s2.Spec.Components.SecuritySchemes["petstore_auth"].Value.Flows = &openapi3.OAuthFlows{}

			setFlow(s1.Spec.Components.SecuritySchemes["petstore_auth"].Value.Flows, name, flow())
			revision := flow()
			revision.AuthorizationURL = "https://auth.example.com/authorize"
			revision.TokenURL = "https://auth.example.com/token"
			revision.RefreshURL = "https://auth.example.com/refresh"
			revision.Scopes["write"] = "write pets"
			setFlow(s2.Spec.Components.SecuritySchemes["petstore_auth"].Value.Flows, name, revision)

			d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
			require.NoError(t, err)
			errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.APIComponentsSecurityUpdatedCheck), d, osm, checker.INFO)

			found := map[string]checker.Level{}
			for _, change := range errs {
				require.Equal(t, name, change.GetArgs()[1], change.GetId())
				found[change.GetId()] = change.GetLevel()
			}
			require.Equal(t, map[string]checker.Level{
				checker.APIComponentsSecurityComponentOauthUrlUpdatedId: checker.WARN,
				checker.APIComponentsSecurityOauthTokenUrlUpdatedId:     checker.WARN,
				checker.APIComponentsSecurityOauthRefreshUrlUpdatedId:   checker.WARN,
				checker.APIComponentSecurityOauthScopeAddedId:           checker.INFO,
			}, found)
		})
	}
}

func TestComponentSecurityOauthRefreshUrlText(t *testing.T) {
	require.Equal(t,
		"the component security scheme `oauth` oauth `password` flow refresh url changed from `https://a.example.com` to `https://b.example.com`",
		checker.ComponentChange{
			Id:   checker.APIComponentsSecurityOauthRefreshUrlUpdatedId,
			Args: []any{"oauth", "password", "https://a.example.com", "https://b.example.com"},
		}.GetUncolorizedText(checker.NewDefaultLocalizer()))
	require.Equal(t,
		"This is a warning because the spec does not say whether credentials obtained through the previous URL are still accepted.",
		checker.NewDefaultLocalizer()(checker.SecuritySchemeURLChangedCommentId))
}
