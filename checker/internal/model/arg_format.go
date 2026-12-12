package model

import "fmt"

// ArgFormat sets a message argument apart from the words around it. The
// reports pass their own: backticks for a plain one, bold quotes for a
// coloured one.
type ArgFormat func(arg string) string

// Quoted is the plain ArgFormat, and the default when a caller passes none.
func Quoted(arg string) string {
	return fmt.Sprintf("`%s`", arg)
}

func formattedValues(args []any, format ArgFormat) []any {
	if format == nil {
		format = Quoted
	}

	result := make([]any, len(args))
	for i, arg := range args {
		result[i] = format(interfaceToString(arg))
	}
	return result
}
