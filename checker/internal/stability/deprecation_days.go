package stability

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	stabilitylevel "github.com/oasdiff/oasdiff/internal/stability"
)

// DeprecationDays is the sunset grace period for an operation. ok is false
// where its stability level doesn't parse.
func DeprecationDays(config *model.Config, extensions map[string]any) (days uint, ok bool) {
	stability, err := stabilitylevel.Level(extensions)
	if err != nil {
		return 0, false
	}
	return daysFor(config, stability), true
}

func daysFor(config *model.Config, stability string) uint {
	switch stability {
	case model.StabilityDraft:
		return 0
	case model.StabilityAlpha:
		return 0
	case model.StabilityBeta:
		return config.MinSunsetBetaDays
	case model.StabilityStable:
		return config.MinSunsetStableDays
	default:
		return config.MinSunsetStableDays
	}
}
