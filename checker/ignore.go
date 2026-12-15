package checker

import (
	"bufio"
	"os"
	"strings"
)

// ignoreLinePath returns the path that a line of an ignore file names: its
// first field that is written as a path, or as a webhook is printed.
func ignoreLinePath(ignoreLine string) string {
	for field := range strings.FieldsSeq(ignoreLine) {
		if strings.HasPrefix(field, "/") || strings.HasPrefix(field, webhookPathPrefix) {
			return field
		}
	}
	return ""
}

func ProcessIgnoredBackwardCompatibilityErrors(level Level, errs Changes, ignoreFile string, l Localizer) (Changes, error) {
	result := make(Changes, 0)

	ignore, err := os.Open(ignoreFile)
	if err != nil {
		return nil, err
	}
	defer func() { _ = ignore.Close() }()
	ignoreScanner := bufio.NewScanner(ignore)

	ignoredErrs := make([]bool, len(errs))
	for ignoreScanner.Scan() {
		ignoreLine := strings.ToLower(ignoreScanner.Text())
		ignorePath := ignoreLinePath(ignoreLine)

		for errIndex, err := range errs {
			if err.GetLevel() != level {
				continue
			}

			if err.MatchIgnore(ignorePath, ignoreLine, l) {
				ignoredErrs[errIndex] = true
			}
		}
	}
	if err := ignoreScanner.Err(); err != nil {
		return nil, err
	}

	for errIndex, err := range errs {
		if !ignoredErrs[errIndex] {
			result = append(result, err)
		}
	}
	return result, nil
}
