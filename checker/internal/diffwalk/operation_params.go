package diffwalk

import (
	"github.com/oasdiff/oasdiff/diff"
)

// OperationParams is what WalkOperationsParameters hands its processor.
type OperationParams struct {
	OpInfo OpInfo
	diff.OperationParameters
}
