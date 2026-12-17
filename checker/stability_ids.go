package checker

import "github.com/oasdiff/oasdiff/checker/internal/stability"

const (
	APIInvalidStabilityLevelId           = stability.APIInvalidStabilityLevelId
	APIStabilityDecreasedId              = stability.APIStabilityDecreasedId
	APIStabilityIncreasedId              = stability.APIStabilityIncreasedId
	RequestPropertyStabilityDecreasedId  = stability.RequestPropertyStabilityDecreasedId
	RequestPropertyStabilityIncreasedId  = stability.RequestPropertyStabilityIncreasedId
	ResponsePropertyStabilityDecreasedId = stability.ResponsePropertyStabilityDecreasedId
	ResponsePropertyStabilityIncreasedId = stability.ResponsePropertyStabilityIncreasedId
)

// ValidateStabilityLevel checks a single extension map using the same levels as the changelog.
func ValidateStabilityLevel(extensions map[string]any) error {
	_, err := stability.Level(extensions)
	return err
}
