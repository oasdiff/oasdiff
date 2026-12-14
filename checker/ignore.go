package checker

import (
	"bufio"
	"os"
	"strings"
)

func ignoreLinePath(ignoreLine string) string {
	ignoreComponents := strings.Fields(ignoreLine)
	pathIndex := -1

	for i, component := range ignoreComponents {
		// a webhook's path is "webhook:<name>", see withWebhookOperations
		if strings.HasPrefix(component, "/") || strings.HasPrefix(component, webhookPathPrefix) {
			pathIndex = i
			break
		}
	}

	if pathIndex == -1 {
		return ""
	}

	return ignoreComponents[pathIndex]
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
