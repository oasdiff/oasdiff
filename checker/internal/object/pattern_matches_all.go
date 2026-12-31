package object

import (
	"regexp/syntax"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/getkin/kin-openapi/openapi3"
)

// ECMA 262 character class definitions for ".", "\s", and "\S" (non-unicode mode).
// Go's regexp/syntax treats "." as [^\n] and "\s" as [\t\n\f\r ], whereas
// ECMA 262 excludes \r, \u2028, and \u2029 from "." and includes \v, \u00a0,
// \u1680, \u2000-\u200a, \u2028, \u2029, \u202f, \u205f, \u3000, and \ufeff
// in "\s". Expanding them before parsing keeps Go's class simplification
// aligned with ECMA 262.
const (
	ecma262DotClass           = "[^\n\r\u2028\u2029]"
	ecma262WhitespaceClass    = "\t-\r \u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000\ufeff"
	ecma262NonWhitespaceClass = "\x00-\x08\x0e-\x1f\x21-\u009f\u00a1-\u167f\u1681-\u1fff\u200b-\u2027\u202a-\u202e\u2030-\u205e\u2060-\u2fff\u3001-\ufefe\uff00-\U0010ffff"
)

// PatternPropertiesCoversAll reports whether schema has a patternProperties
// entry whose pattern provably matches every property name. When one does,
// additionalProperties applies to no key.
func PatternPropertiesCoversAll(schema *openapi3.Schema) bool {
	if schema == nil {
		return false
	}
	for pattern := range schema.PatternProperties {
		if PatternMatchesAllNames(pattern) {
			return true
		}
	}
	return false
}

// PatternMatchesAllNames reports whether pattern provably matches every string
// under both ECMA 262 (JSON Schema) and Go RE2 unanchored matching.
//
// It returns false if pattern uses Go-specific or ECMA-262-divergent syntax,
// cannot be compiled by Go's regexp engine, or cannot be proved to accept
// every string (including the empty string and all line terminators).
func PatternMatchesAllNames(pattern string) bool {
	normalized, ok := normalizeForECMA262(pattern)
	if !ok {
		return false
	}
	re, err := syntax.Parse(normalized, syntax.Perl)
	if err != nil {
		return false
	}
	if hasQuantifiedAssertion(re) {
		return false
	}
	return matchesEveryString(re.Simplify())
}

// normalizeForECMA262 validates that pattern avoids Go-only or
// ECMA-262-divergent constructs and expands ".", "\s", and "\S" to their
// ECMA 262 character classes so syntax.Parse(normalized, syntax.Perl) cannot
// over-approximate matches:
//   - rejects invalid UTF-8 and non-BMP runes (> U+FFFF), which split into
//     UTF-16 surrogate pairs in ECMA 262 non-unicode regexes (changing both
//     character class ranges and quantifiers like "😀*")
//   - rejects inline flags and Go group extensions "(?..." other than "(?:..."
//   - rejects Go-only escapes (\A, \z, \Q, \E, \p, \P, \a, \x{...})
//   - rejects character classes starting with "]" ("[]" or "[^]") where
//     ECMA 262 ends the class immediately while Go treats "]" as a literal
//   - rejects POSIX bracket expressions ("[:", "[.", "[=") inside "[...]"
//   - rejects "\s"/"\S" adjacent to "-" inside "[...]" to prevent range capture
func normalizeForECMA262(pattern string) (string, bool) {
	if !utf8.ValidString(pattern) {
		return "", false
	}
	for _, r := range pattern {
		if r > 0xFFFF {
			return "", false
		}
	}

	var b strings.Builder
	b.Grow(len(pattern))
	inClass := false
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		if c == '\\' {
			if i+1 >= len(pattern) {
				return "", false
			}
			next := pattern[i+1]
			switch next {
			case 'A', 'z', 'Q', 'E', 'p', 'P', 'a':
				return "", false
			case 'x':
				if i+2 < len(pattern) && pattern[i+2] == '{' {
					return "", false
				}
			case 's', 'S':
				if inClass {
					if (i > 0 && pattern[i-1] == '-') || (i+2 < len(pattern) && pattern[i+2] == '-') {
						return "", false
					}
					if next == 's' {
						b.WriteString(ecma262WhitespaceClass)
					} else {
						b.WriteString(ecma262NonWhitespaceClass)
					}
				} else if next == 's' {
					b.WriteByte('[')
					b.WriteString(ecma262WhitespaceClass)
					b.WriteByte(']')
				} else {
					b.WriteString("[^")
					b.WriteString(ecma262WhitespaceClass)
					b.WriteByte(']')
				}
				i++
				continue
			}
			b.WriteByte(c)
			b.WriteByte(next)
			i++
			continue
		}
		if inClass {
			switch c {
			case '[':
				if i+1 < len(pattern) {
					if next := pattern[i+1]; next == ':' || next == '.' || next == '=' {
						return "", false
					}
				}
			case ']':
				inClass = false
			}
			b.WriteByte(c)
			continue
		}
		switch c {
		case '.':
			b.WriteString(ecma262DotClass)
		case '(':
			if i+1 < len(pattern) && pattern[i+1] == '?' {
				if i+2 >= len(pattern) || pattern[i+2] != ':' {
					return "", false
				}
			}
			b.WriteByte(c)
		case '[':
			inClass = true
			next := i + 1
			if next < len(pattern) && pattern[next] == '^' {
				next++
			}
			if next < len(pattern) && pattern[next] == ']' {
				return "", false
			}
			b.WriteByte(c)
		default:
			b.WriteByte(c)
		}
	}
	if inClass {
		return "", false
	}
	return b.String(), true
}

// hasQuantifiedAssertion reports whether re applies a repetition directly to a
// zero-width assertion (such as ^* or $?), which Go accepts but ECMA 262
// rejects as a syntax error.
func hasQuantifiedAssertion(re *syntax.Regexp) bool {
	switch re.Op {
	case syntax.OpStar, syntax.OpPlus, syntax.OpQuest, syntax.OpRepeat:
		if len(re.Sub) == 1 && isAssertion(re.Sub[0].Op) {
			return true
		}
	}
	return slices.ContainsFunc(re.Sub, hasQuantifiedAssertion)
}

func isAssertion(op syntax.Op) bool {
	switch op {
	case syntax.OpBeginLine, syntax.OpEndLine, syntax.OpBeginText, syntax.OpEndText,
		syntax.OpWordBoundary, syntax.OpNoWordBoundary:
		return true
	}
	return false
}

// matchesEveryString reports whether the simplified regexp re provably matches
// every string under unanchored matching.
func matchesEveryString(re *syntax.Regexp) bool {
	if matchesEmptyUnanchored(re) {
		return true
	}
	switch re.Op {
	case syntax.OpBeginText, syntax.OpEndText:
		return true
	case syntax.OpCapture:
		return len(re.Sub) == 1 && matchesEveryString(re.Sub[0])
	case syntax.OpAlternate:
		return slices.ContainsFunc(re.Sub, matchesEveryString)
	case syntax.OpConcat:
		return concatMatchesEveryString(re.Sub)
	}
	return false
}

// matchesEmptyUnanchored reports whether re matches the empty string at any
// position in any input (without depending on anchors or word boundaries).
func matchesEmptyUnanchored(re *syntax.Regexp) bool {
	switch re.Op {
	case syntax.OpEmptyMatch, syntax.OpStar, syntax.OpQuest:
		return true
	case syntax.OpCapture:
		return len(re.Sub) == 1 && matchesEmptyUnanchored(re.Sub[0])
	case syntax.OpConcat:
		for _, sub := range re.Sub {
			if !matchesEmptyUnanchored(sub) {
				return false
			}
		}
		return true
	case syntax.OpAlternate:
		return slices.ContainsFunc(re.Sub, matchesEmptyUnanchored)
	}
	return false
}

// concatMatchesEveryString proves three sound forms of concatenation:
//  1. start-anchored only (e.g. ^.*): every part is ^ or matches "".
//  2. end-anchored only (e.g. .*$): every part is $ or matches "".
//  3. both-anchored (e.g. ^[\s\S]*$): all ^ come before a part that matches
//     any full string, all $ come after it, and every other part matches "".
func concatMatchesEveryString(subs []*syntax.Regexp) bool {
	allBeginOrEmpty := true
	allEndOrEmpty := true
	for _, sub := range subs {
		if sub.Op != syntax.OpBeginText && !matchesEmptyUnanchored(sub) {
			allBeginOrEmpty = false
		}
		if sub.Op != syntax.OpEndText && !matchesEmptyUnanchored(sub) {
			allEndOrEmpty = false
		}
	}
	if allBeginOrEmpty || allEndOrEmpty {
		return true
	}

	lastBegin := -1
	firstEnd := len(subs)
	hasFullMatch := false
	for i, sub := range subs {
		switch {
		case sub.Op == syntax.OpBeginText:
			lastBegin = i
		case sub.Op == syntax.OpEndText:
			if firstEnd == len(subs) {
				firstEnd = i
			}
		case matchesFullString(sub):
			// Counted after verifying anchor order below.
		case matchesEmptyUnanchored(sub):
		default:
			return false
		}
	}
	if lastBegin >= firstEnd {
		return false
	}
	for i := lastBegin + 1; i < firstEnd; i++ {
		if matchesFullString(subs[i]) {
			hasFullMatch = true
			break
		}
	}
	return hasFullMatch
}

func matchesFullString(re *syntax.Regexp) bool {
	switch re.Op {
	case syntax.OpStar:
		return len(re.Sub) == 1 && matchesAnyChar(re.Sub[0])
	case syntax.OpCapture:
		return len(re.Sub) == 1 && matchesFullString(re.Sub[0])
	case syntax.OpAlternate:
		return slices.ContainsFunc(re.Sub, matchesFullString)
	}
	return false
}

func matchesAnyChar(re *syntax.Regexp) bool {
	switch re.Op {
	case syntax.OpAnyChar:
		return true
	case syntax.OpCharClass:
		return len(re.Rune) == 2 && re.Rune[0] == 0 && re.Rune[1] == unicode.MaxRune
	case syntax.OpCapture:
		return len(re.Sub) == 1 && matchesAnyChar(re.Sub[0])
	case syntax.OpAlternate:
		return slices.ContainsFunc(re.Sub, matchesAnyChar)
	}
	return false
}
