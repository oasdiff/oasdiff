package diff

import "github.com/getkin/kin-openapi/openapi3"

// namedSpec is a spec and the name that an error message calls it by.
type namedSpec struct {
	spec *openapi3.T
	name string
}
