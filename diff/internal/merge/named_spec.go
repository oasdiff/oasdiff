package merge

import "github.com/getkin/kin-openapi/openapi3"

// NamedSpec is a spec and the name that an error message calls it by.
type NamedSpec struct {
	Spec *openapi3.T
	Name string
}
