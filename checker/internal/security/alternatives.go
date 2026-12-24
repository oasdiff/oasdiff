package security

import (
	"strings"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/diff"
)

// Alternatives names every alternative of a security list the way the
// security findings name one, separated by " | ".
func Alternatives(securityRequirements openapi3.SecurityRequirements) string {
	alternatives := make([]string, len(securityRequirements))
	for i, securityRequirement := range securityRequirements {
		alternatives[i] = diff.SecurityAlternative{Schemes: securityRequirement}.String()
	}
	return strings.Join(alternatives, " | ")
}
