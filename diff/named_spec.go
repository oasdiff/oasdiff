package diff

import (
	"github.com/oasdiff/oasdiff/diff/internal/merge"
	"github.com/oasdiff/oasdiff/load"
)

// namedSpecs returns the specs, each named by where it was loaded from.
func namedSpecs(specInfos []*load.SpecInfo) []merge.NamedSpec {
	result := make([]merge.NamedSpec, len(specInfos))
	for i, specInfo := range specInfos {
		result[i] = merge.NamedSpec{Spec: specInfo.Spec, Name: specInfo.Source.DisplayPath()}
	}
	return result
}
