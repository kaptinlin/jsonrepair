package jsonrepair

import (
	"strings"

	"github.com/go-json-experiment/json"
)

// parseNumber parses a number, repairing a missing zero ("-", ".3", "2.",
// "2e") and quoting a number with leading zeros ("05"). It doesn't consume
// a token that only looks like the start of a number, such as "e5" or "2e3.4".
func parseNumber(text *[]rune, i *int, output *strings.Builder) bool {
	start := *i
	var num strings.Builder
	invalid := false
	charAt := func(k int) rune {
		if k < len(*text) {
			return (*text)[k]
		}
		return 0
	}
	digitAt := func(k int) bool {
		return k < len(*text) && isDigit((*text)[k])
	}
	parseDigits := func() {
		for digitAt(*i) {
			num.WriteRune((*text)[*i])
			*i++
		}
	}

	if charAt(*i) == codeMinus {
		num.WriteRune(codeMinus)
		*i++
		if !digitAt(*i) && atEndOfNumber(text, i) {
			// repair missing zero after minus like in "-"
			num.WriteByte('0')
		}
	}

	if charAt(*i) == '0' && digitAt(*i+1) {
		// the number has leading zeros like "00123" or "001.23"
		invalid = true
	}

	parseDigits()

	if charAt(*i) == codeDot {
		if s := num.String(); s == "" || s == "-" {
			// repair missing leading zero before dot like in ".3" or "-.3"
			num.WriteByte('0')
		}
		num.WriteRune(codeDot)
		*i++
		if !digitAt(*i) {
			// repair a truncated number like "2." into "2.0"
			num.WriteByte('0')
		}
		parseDigits()
	}

	if *i == start {
		return false
	}

	if c := charAt(*i); c == codeLowercaseE || c == codeUppercaseE {
		if num.String() == "-" {
			invalid = true
		}
		num.WriteRune(c)
		*i++
		if c := charAt(*i); c == codeMinus || c == codePlus {
			num.WriteRune(c)
			*i++
		}
		if !digitAt(*i) {
			// repair a truncated number like "2e" into "2e0"
			num.WriteByte('0')
		}
		parseDigits()
	}

	// if this isn't the end of the number, let it be parsed as another type
	if !atEndOfNumber(text, i) {
		*i = start
		return false
	}

	if invalid {
		output.WriteByte('"')
		output.WriteString(string((*text)[start:*i]))
		output.WriteByte('"')
	} else {
		output.WriteString(num.String())
	}
	return true
}

// jsonKeywords maps JSON and Python keyword names to their JSON equivalents.
var jsonKeywords = []struct{ name, value string }{
	{"true", "true"}, {"false", "false"}, {"null", "null"},
	{"True", "true"}, {"False", "false"}, {"None", "null"},
}

// parseKeywords parses JSON keywords (true, false, null) and Python keywords (True, False, None).
func parseKeywords(text *[]rune, i *int, output *strings.Builder) bool {
	for _, kw := range jsonKeywords {
		if parseKeyword(text, i, output, kw.name, kw.value) {
			return true
		}
	}
	return false
}

// parseKeyword parses a specific keyword from the input text.
func parseKeyword(text *[]rune, i *int, output *strings.Builder, name, value string) bool {
	end := *i + len(name)
	if end > len(*text) || string((*text)[*i:end]) != name {
		return false
	}
	if end < len(*text) && !isDelimiter((*text)[end]) && !isWhitespace((*text)[end]) && !isSpecialWhitespace((*text)[end]) {
		return false
	}

	output.WriteString(value)
	*i = end
	return true
}

func hasURLPrefix(text []rune, start int) bool {
	for _, prefix := range []string{"https://", "http://", "ftp://"} {
		end := start + len(prefix)
		if end <= len(text) && strings.EqualFold(string(text[start:end]), prefix) {
			return true
		}
	}
	return false
}

// parseUnquotedStringWithMode parses unquoted strings with a mode parameter to control URL parsing.
func parseUnquotedStringWithMode(text *[]rune, i *int, output *strings.Builder, isKey bool, depth int) (bool, error) {
	start := *i

	if *i >= len(*text) {
		return false, nil
	}

	// Check for function name start (MongoDB/JSONP function calls)
	if isFunctionNameCharStart((*text)[*i]) {
		for *i < len(*text) && isFunctionNameChar((*text)[*i]) {
			*i++
		}

		j := *i
		for j < len(*text) && (isWhitespace((*text)[j]) || isSpecialWhitespace((*text)[j])) {
			j++
		}

		if j < len(*text) && (*text)[j] == codeOpenParenthesis {
			childDepth, err := nextNestingDepth(depth, j)
			if err != nil {
				return false, err
			}

			*i = j + 1
			if _, err := parseValue(text, i, output, childDepth); err != nil {
				return false, err
			}

			if *i < len(*text) && (*text)[*i] == codeCloseParenthesis {
				*i++
				if *i < len(*text) && (*text)[*i] == codeSemicolon {
					*i++
				}
			}
			return true, nil
		}
	}

	// Check if this starts with a URL pattern (only when not parsing a key)
	isURL := !isKey && hasURLPrefix(*text, start)

	if isURL {
		for *i < len(*text) && isURLChar((*text)[*i]) {
			*i++
		}
	} else {
		for *i < len(*text) && !isUnquotedStringDelimiter((*text)[*i]) && !isQuote((*text)[*i]) {
			if isKey && (*text)[*i] == codeColon {
				break
			}
			*i++
		}
	}

	if *i <= start {
		return false, nil
	}

	for *i > start && isWhitespace((*text)[*i-1]) {
		*i--
	}

	symbol := string((*text)[start:*i])

	if symbol == "undefined" {
		output.WriteString("null")
	} else {
		output.WriteByte('"')
		for _, char := range symbol {
			if isSingleQuoteLike(char) || isDoubleQuoteLike(char) {
				output.WriteByte('"')
			} else {
				output.WriteRune(char)
			}
		}
		output.WriteByte('"')
	}

	if *i < len(*text) && (*text)[*i] == codeDoubleQuote {
		*i++
	}

	return true, nil
}

func isRegexFlag(char rune) bool {
	switch char {
	case 'd', 'g', 'i', 'm', 's', 'u', 'v', 'y':
		return true
	default:
		return false
	}
}

// parseRegex parses a regex literal like /pattern/flags and wraps it in quotes.
func parseRegex(text *[]rune, i *int, output *strings.Builder) bool {
	if *i >= len(*text) || (*text)[*i] != codeSlash {
		return false
	}

	start := *i
	*i++
	inCharClass := false
	escaped := false
	closed := false

	for *i < len(*text) && !closed {
		char := (*text)[*i]
		switch {
		case escaped:
			escaped = false
		case char == codeBackslash:
			escaped = true
		case char == codeOpeningBracket:
			inCharClass = true
		case char == codeClosingBracket:
			inCharClass = false
		case char == codeSlash && !inCharClass:
			closed = true
		}
		*i++
	}

	for *i < len(*text) && isRegexFlag((*text)[*i]) {
		*i++
	}

	// json.Marshal properly escapes quotes, backslashes, and other special
	// characters in the regex content, preventing XSS when repaired JSON is
	// parsed with eval. See josdejong/jsonrepair#150.
	// json.Marshal cannot fail for a valid UTF-8 string derived from runes.
	regexContent := string((*text)[start:*i])
	jsonBytes, _ := json.Marshal(regexContent)
	output.Write(jsonBytes)
	return true
}
