package model

import (
	"fmt"
	"strings"
)

// CommentId returns the id of the comment that belongs to a rule id or to a
// disclaimer.
func commentId(id string) string {
	return id + "-comment"
}

// interfaceToString renders a message argument as text.
func interfaceToString(arg any) string {
	if arg == nil {
		return "undefined"
	}

	if argString, ok := arg.(string); ok {
		return argString
	}

	if argStringList, ok := arg.([]string); ok {
		return strings.Join(argStringList, ", ")
	}

	if argInt, ok := arg.(int); ok {
		return fmt.Sprintf("%d", argInt)
	}

	if argUint64, ok := arg.(uint64); ok {
		return fmt.Sprintf("%d", argUint64)
	}

	if argFloat64, ok := arg.(float64); ok {
		return fmt.Sprintf("%.2f", argFloat64)
	}

	if argBool, ok := arg.(bool); ok {
		return fmt.Sprintf("%t", argBool)
	}

	return fmt.Sprintf("%v", arg)
}

// CombineDetails combines multiple detail strings, filtering out empty ones.
func CombineDetails(details ...string) string {
	var result string
	for _, d := range details {
		if d != "" {
			if result != "" {
				result += " "
			}
			result += d
		}
	}
	return result
}
