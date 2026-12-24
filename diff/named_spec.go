package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/load"
)

// namedSpec is a spec and the name that an error message calls it by.
type namedSpec struct {
	spec *openapi3.T
	name string
}

// namedSpecs returns the specs, each named by where it was loaded from.
func namedSpecs(specInfos []*load.SpecInfo) []namedSpec {
	result := make([]namedSpec, len(specInfos))
	for i, specInfo := range specInfos {
		result[i] = namedSpec{specInfo.Spec, specInfo.Source.DisplayPath()}
	}
	return result
}
