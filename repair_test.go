package jsonrepair

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/go-json-experiment/json"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestParseFullJSONObject tests parsing a full JSON object.
func TestParseFullJSONObject(t *testing.T) {
	t.Parallel()

	text := `{"a":2.3e100,"b":"str","c":null,"d":false,"e":[1,2,3]}`
	parsed, err := Repair(text)
	require.NoError(t, err)
	assert.Equal(t, text, parsed)
}

// TestParseWhitespace tests parsing JSON with whitespace.
func TestParseWhitespace(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, "  { \n } \t ")
}

// TestParseObject tests parsing JSON objects.
func TestParseObject(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, "{}")
	assertRepairEqual(t, "{  }")
	assertRepairEqual(t, `{"a": {}}`)
	assertRepairEqual(t, `{"a": "b"}`)
	assertRepairEqual(t, `{"a": 2}`)
}

// TestParseArray tests parsing JSON arrays.
func TestParseArray(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, "[]")
	assertRepairEqual(t, "[  ]")
	assertRepairEqual(t, "[1,2,3]")
	assertRepairEqual(t, "[ 1 , 2 , 3 ]")
	assertRepairEqual(t, "[1,2,[3,4,5]]")
	assertRepairEqual(t, "[{}]")
	assertRepairEqual(t, `{"a":[]}`)
	assertRepairEqual(t, `[1, "hi", true, false, null, {}, []]`)
}

// TestParseNumber tests parsing JSON numbers.
func TestParseNumber(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, "23")
	assertRepairEqual(t, "0")
	assertRepairEqual(t, "0e+2")
	assertRepairEqual(t, "0.0")
	assertRepairEqual(t, "-0")
	assertRepairEqual(t, "2.3")
	assertRepairEqual(t, "2300e3")
	assertRepairEqual(t, "2300e+3")
	assertRepairEqual(t, "2300e-3")
	assertRepairEqual(t, "-2")
	assertRepairEqual(t, "2e-3")
	assertRepairEqual(t, "2.3e-3")
}

// TestParseString tests parsing JSON strings.
func TestParseString(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, `"str"`)
	assertRepairEqual(t, "\"\\\"\\\\\\/\\b\\f\\n\\r\\t\"")
	assertRepairEqual(t, `"\\u260E"`)
}

// TestParseKeywords tests parsing JSON keywords.
func TestParseKeywords(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, "true")
	assertRepairEqual(t, "false")
	assertRepairEqual(t, "null")
}

// TestCorrectlyHandleStringsEqualingDelimiter tests handling strings that equal a JSON delimiter.
func TestCorrectlyHandleStringsEqualingDelimiter(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, `""`)
	assertRepairEqual(t, `"["`)
	assertRepairEqual(t, `"]"`)
	assertRepairEqual(t, `"{"`)
	assertRepairEqual(t, `"}"`)
	assertRepairEqual(t, `":"`)
	assertRepairEqual(t, `","`)
}

// TestSupportsUnicodeCharactersInString tests parsing strings with Unicode characters.
func TestSupportsUnicodeCharactersInString(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, `"★"`)
	assertRepairEqual(t, `"\u2605"`)
	assertRepairEqual(t, `"😀"`)
	assertRepairEqual(t, `"\ud83d\ude00"`)
	assertRepairEqual(t, `"айнформация"`)
}

// TestSupportsEscapedUnicodeCharactersInString tests parsing strings with escaped Unicode characters.
func TestSupportsEscapedUnicodeCharactersInString(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, `"\\u2605"`)
	assertRepairEqual(t, `"\\u2605A"`)
	assertRepairEqual(t, `"\\ud83d\\ude00"`)
	assertRepairEqual(t, `"\\u0439\\u043d\\u0444\\u043e\\u0440\\u043c\\u0430\\u0446\\u0438\\u044f"`)
}

// TestSupportsUnicodeCharactersInKey tests parsing JSON objects with Unicode characters in keys.
func TestSupportsUnicodeCharactersInKey(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, `{"★":true}`)
	assertRepairEqual(t, `{"\u2605":true}`)
	assertRepairEqual(t, `{"😀":true}`)
	assertRepairEqual(t, `{"\ud83d\ude00":true}`)
}

// TestShouldRepairUnquotedUrl tests repairing unquoted URLs.
func TestShouldRepairUnquotedUrl(t *testing.T) {
	t.Parallel()

	assertRepair(t, `https://www.example.com/`, `"https://www.example.com/"`)
	assertRepair(t, `{url:https://www.example.com/}`, `{"url":"https://www.example.com/"}`)
	assertRepair(t, `{url:https://www.example.com/,"id":2}`, `{"url":"https://www.example.com/","id":2}`)
	assertRepair(t, `[https://www.example.com/]`, `["https://www.example.com/"]`)
	assertRepair(t, `[https://www.example.com/,2]`, `["https://www.example.com/",2]`)
	assertRepair(t, `HTTPS://www.example.com/a%20b?q=1`, `"HTTPS://www.example.com/a%20b?q=1"`)
	assertRepair(t, `{url:HTTPS://www.example.com/a%20b}`, `{"url":"HTTPS://www.example.com/a%20b"}`)
}

// TestShouldRepairUrlWithMissingEndQuote tests repairing URLs with missing end quotes.
func TestShouldRepairUrlWithMissingEndQuote(t *testing.T) {
	t.Parallel()

	assertRepair(t, `"https://www.example.com/`, `"https://www.example.com/"`)
	assertRepair(t, `{"url":"https://www.example.com/}`, `{"url":"https://www.example.com/"}`)
	assertRepair(t, `{"url":"https://www.example.com/,"id":2}`, `{"url":"https://www.example.com/","id":2}`)
	assertRepair(t, `["https://www.example.com/]`, `["https://www.example.com/"]`)
	assertRepair(t, `["https://www.example.com/,2]`, `["https://www.example.com/",2]`)
}

// TestShouldRepairMissingEndQuoteAdvanced tests advanced cases of missing end quotes.
func TestShouldRepairMissingEndQuoteAdvanced(t *testing.T) {
	t.Parallel()

	assertRepair(t, `"12:20`, `"12:20"`)
	assertRepair(t, `{"time":"12:20}`, `{"time":"12:20"}`)
	assertRepair(t, `{"date":2024-10-18T18:35:22.229Z}`, `{"date":"2024-10-18T18:35:22.229Z"}`)
	assertRepair(t, `"She said:`, `"She said:"`)
	assertRepair(t, `{"text": "She said:`, `{"text": "She said:"}`)
	assertRepair(t, `["hello, world]`, `["hello", "world"]`)
	assertRepair(t, `["hello,"world"]`, `["hello","world"]`)
}

func TestShouldRepairLongTruncatedURL(t *testing.T) {
	t.Parallel()

	pad := strings.Repeat("a", 23)
	input := fmt.Sprintf("[\"%shttps:/", pad)
	expected := fmt.Sprintf("[\"%shttps:\",\"/\"]", pad)
	assertRepair(t, input, expected)
}

// TestShouldRepairStringWithCommas tests strings containing commas that need special handling.
func TestShouldRepairStringWithCommas(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{"a":"b}`, `{"a":"b"}`)
	assertRepair(t, `{"a":"b,"c":"d"}`, `{"a":"b","c":"d"}`)

	assertRepair(t, `{"a":"b,c,"d":"e"}`, `{"a":"b,c","d":"e"}`)
	assertRepair(t, `{a:"b,c,"d":"e"}`, `{"a":"b,c","d":"e"}`)
}

// TestShouldRepairComplexStringCases tests advanced string parsing scenarios.
func TestShouldRepairComplexStringCases(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{"text":"Hello, world,"next":"value"}`, `{"text":"Hello, world","next":"value"}`)
	assertRepair(t, `{"a":"b,c,d,"e":"f"}`, `{"a":"b,c,d","e":"f"}`)
	assertRepair(t, `[1,"hello,world,"2]`, `[1,"hello,world",2]`)
}

// TestShouldRepairEscapedCommaBeforeDelimiter tests repairing escaped commas before delimiters.
func TestShouldRepairEscapedCommaBeforeDelimiter(t *testing.T) {
	t.Parallel()

	assertRepair(t, "\"foo\\,\"x", "[\n\"foo\",\"x\"\n]")
}

func TestShouldPreserveEscapedQuotesInPathLikeStrings(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "apostrophe before brackets and commas",
			input: `{'a':['/it\'s [1,2,]']}`,
			want:  `{"a":["/it's [1,2,]"]}`,
		},
		{
			name:  "apostrophe without delimiters",
			input: `{'a':'/it\'s'}`,
			want:  `{"a":"/it's"}`,
		},
		{
			name:  "apostrophe without path prefix",
			input: `{'a':'it\'s'}`,
			want:  `{"a":"it's"}`,
		},
		{
			name:  "double quotes before comma and braces",
			input: `{"a":["/say \"hi\", {x}",],}`,
			want:  `{"a":["/say \"hi\", {x}"]}`,
		},
		{
			name:  "double quotes without delimiters",
			input: `{"a":["/say \"hi\""],}`,
			want:  `{"a":["/say \"hi\""]}`,
		},
		{
			name:  "double quote without path prefix",
			input: `{"a":["x \", y"],}`,
			want:  `{"a":["x \", y"]}`,
		},
		{
			name:  "escaped double quotes in single quoted string",
			input: `{'a':'/say \"hi\", {x}'}`,
			want:  `{"a":"/say \"hi\", {x}"}`,
		},
		{
			name:  "unicode before escaped quotes",
			input: `{"a":["/说 \"你好\", {x}",],}`,
			want:  `{"a":["/说 \"你好\", {x}"]}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assertRepair(t, tt.input, tt.want)
		})
	}
}

// TestShouldParseUnquotedString tests parsing unquoted strings.
func TestShouldParseUnquotedString(t *testing.T) {
	t.Parallel()

	assertRepair(t, `hello world`, `"hello world"`)
	assertRepair(t, `She said: no way`, `"She said: no way"`)
	assertRepair(t, `["This is C(2)", "This is F(3)]`, `["This is C(2)", "This is F(3)"]`)
	assertRepair(t, `["This is C(2)", This is F(3)]`, `["This is C(2)", "This is F(3)"]`)
}

func TestParseUnquotedStringWithModeValueParsesURLs(t *testing.T) {
	t.Parallel()

	text := []rune(`https://www.example.com/path?q=1`)
	var output strings.Builder
	index := 0

	processed, err := parseUnquotedStringWithMode(&text, &index, &output, false, 0)
	require.NoError(t, err)

	require.True(t, processed)
	assert.Equal(t, len(text), index)
	assert.Equal(t, `"https://www.example.com/path?q=1"`, output.String())
}

// TestShouldAddMissingQuotes tests repairing missing quotes in JSON.
func TestShouldAddMissingQuotes(t *testing.T) {
	t.Parallel()

	assertRepair(t, `abc`, `"abc"`)
	assertRepair(t, `hello   world`, `"hello   world"`)
	assertRepair(t, "{\nmessage: hello world\n}", "{\n\"message\": \"hello world\"\n}")
	assertRepair(t, `{a:2}`, `{"a":2}`)
	assertRepair(t, `{a: 2}`, `{"a": 2}`)
	assertRepair(t, `{2: 2}`, `{"2": 2}`)
	assertRepair(t, `{true: 2}`, `{"true": 2}`)
	assertRepair(t, "{\n  a: 2\n}", "{\n  \"a\": 2\n}")
	assertRepair(t, `[a,b]`, `["a","b"]`)
	assertRepair(t, "[\na,\nb\n]", "[\n\"a\",\n\"b\"\n]")
}

// TestShouldAddMissingEndQuote tests repairing missing end quotes in JSON.
func TestShouldAddMissingEndQuote(t *testing.T) {
	t.Parallel()

	assertRepair(t, `"abc`, `"abc"`)
	assertRepair(t, `'abc`, `"abc"`)
	assertRepair(t, "\u2018abc", `"abc"`)
	assertRepair(t, `"it's working`, `"it's working"`)
	assertRepair(t, `["abc+/*comment*/"def"]`, `["abcdef"]`)
	assertRepair(t, `["abc/*comment*/+"def"]`, `["abcdef"]`)
	assertRepair(t, `["abc,/*comment*/"def"]`, `["abc","def"]`)
}

// TestShouldRepairTruncatedJSON tests repairing truncated JSON.
func TestShouldRepairTruncatedJSON(t *testing.T) {
	t.Parallel()

	assertRepair(t, `"foo`, `"foo"`)
	assertRepair(t, `[`, `[]`)
	assertRepair(t, `["foo`, `["foo"]`)
	assertRepair(t, `["foo"`, `["foo"]`)
	assertRepair(t, `["foo",`, `["foo"]`)
	assertRepair(t, `{"foo":"bar"`, `{"foo":"bar"}`)
	assertRepair(t, `{"foo":"bar`, `{"foo":"bar"}`)
	assertRepair(t, `{"foo":`, `{"foo":null}`)
	assertRepair(t, `{"foo"`, `{"foo":null}`)
	assertRepair(t, `{"foo`, `{"foo":null}`)
	assertRepair(t, `{`, `{}`)
	assertRepair(t, `2.`, `2.0`)
	assertRepair(t, `2e`, `2e0`)
	assertRepair(t, `2e+`, `2e+0`)
	assertRepair(t, `2e-`, `2e-0`)
	assertRepair(t, `{"foo":"bar\u20`, `{"foo":"bar"}`)
	assertRepair(t, `"\u`, `""`)
	assertRepair(t, `"\u2`, `""`)
	assertRepair(t, `"\u260`, `""`)
	assertRepair(t, `"\u2605`, `"\u2605"`)
	assertRepair(t, `{"s \ud`, `{"s": null}`)
	assertRepair(t, `{"message": "it's working`, `{"message": "it's working"}`)
	assertRepair(t, `{"text":"Hello Sergey,I hop`, `{"text":"Hello Sergey,I hop"}`)
	assertRepair(t, `{"message": "with, multiple, commma's, you see?`, `{"message": "with, multiple, commma's, you see?"}`)
}

// TestShouldRepairEllipsisInArray tests repairing ellipses in JSON arrays.
func TestShouldRepairEllipsisInArray(t *testing.T) {
	t.Parallel()

	assertRepair(t, `[1,2,3,...]`, `[1,2,3]`)
	assertRepair(t, `[1, 2, 3, ... ]`, `[1, 2, 3  ]`)
	assertRepair(t, `[1,2,3,/*comment1*/.../*comment2*/]`, `[1,2,3]`)
	assertRepair(t, "[\n  1,\n  2,\n  3,\n  /*comment1*/  .../*comment2*/\n]", "[\n  1,\n  2,\n  3\n    \n]")
	assertRepair(t, `{"array":[1,2,3,...]}`, `{"array":[1,2,3]}`)
	assertRepair(t, `[1,2,3,...,9]`, `[1,2,3,9]`)
	assertRepair(t, `[...,7,8,9]`, `[7,8,9]`)
	assertRepair(t, `[..., 7,8,9]`, `[ 7,8,9]`)
	assertRepair(t, `[...]`, `[]`)
	assertRepair(t, `[ ... ]`, `[  ]`)
}

// TestShouldRepairEllipsisInObject tests repairing ellipses in JSON objects.
func TestShouldRepairEllipsisInObject(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{"a":2,"b":3,...}`, `{"a":2,"b":3}`)
	assertRepair(t, `{"a":2,"b":3,/*comment1*/.../*comment2*/}`, `{"a":2,"b":3}`)
	assertRepair(t, "{\n  \"a\":2,\n  \"b\":3,\n  /*comment1*/.../*comment2*/\n}", "{\n  \"a\":2,\n  \"b\":3\n  \n}")
	assertRepair(t, `{"a":2,"b":3, ... }`, `{"a":2,"b":3  }`)
	assertRepair(t, `{"nested":{"a":2,"b":3, ... }}`, `{"nested":{"a":2,"b":3  }}`)
	assertRepair(t, `{"a":2,"b":3,...,"z":26}`, `{"a":2,"b":3,"z":26}`)
	assertRepair(t, `{"a":2,"b":3,...}`, `{"a":2,"b":3}`)
	assertRepair(t, `{...}`, `{}`)
	assertRepair(t, `{ ... }`, `{  }`)
}

// TestShouldAddMissingStartQuote tests repairing missing start quotes in JSON.
func TestShouldAddMissingStartQuote(t *testing.T) {
	t.Parallel()

	assertRepair(t, `abc"`, `"abc"`)
	assertRepair(t, `[a","b"]`, `["a","b"]`)
	assertRepair(t, `[a",b"]`, `["a","b"]`)
	assertRepair(t, `{"a":"foo","b":"bar"}`, `{"a":"foo","b":"bar"}`)
	assertRepair(t, `{a":"foo","b":"bar"}`, `{"a":"foo","b":"bar"}`)
	assertRepair(t, `{"a":"foo",b":"bar"}`, `{"a":"foo","b":"bar"}`)
	assertRepair(t, `{"a":foo","b":"bar"}`, `{"a":"foo","b":"bar"}`)
}

// TestShouldStopAtFirstNextReturnWhenMissingEndQuote tests stopping at the next return when missing an end quote.
func TestShouldStopAtFirstNextReturnWhenMissingEndQuote(t *testing.T) {
	t.Parallel()

	assertRepair(t, "[\n\"abc,\n\"def\"\n]", "[\n\"abc\",\n\"def\"\n]")
	assertRepair(t, "[\n\"abc,  \n\"def\"\n]", "[\n\"abc\",  \n\"def\"\n]")
	assertRepair(t, "[\"abc]\n", "[\"abc\"]\n")
	assertRepair(t, "[\"abc  ]\n", "[\"abc\"  ]\n")
	assertRepair(t, "[\n[\n\"abc\n]\n]\n", "[\n[\n\"abc\"\n]\n]\n")
}

// TestShouldReplaceSingleQuotesWithDoubleQuotes tests replacing single quotes with double quotes in JSON.
func TestShouldReplaceSingleQuotesWithDoubleQuotes(t *testing.T) {
	t.Parallel()

	assertRepair(t, "{'a':2}", "{\"a\":2}")
	assertRepair(t, "{'a':'foo'}", "{\"a\":\"foo\"}")
	assertRepair(t, "{\"a\":'foo'}", "{\"a\":\"foo\"}")
	assertRepair(t, "{a:'foo',b:'bar'}", "{\"a\":\"foo\",\"b\":\"bar\"}")
}

// TestShouldReplaceSpecialQuotesWithDoubleQuotes tests replacing special quotes with double quotes in JSON.
func TestShouldReplaceSpecialQuotesWithDoubleQuotes(t *testing.T) {
	t.Parallel()

	assertRepair(t, "{“a”:“b”}", "{\"a\":\"b\"}")
	assertRepair(t, "{‘a’:‘b’}", "{\"a\":\"b\"}")
	assertRepair(t, "{`a´:`b´}", "{\"a\":\"b\"}")
}

// TestShouldNotReplaceSpecialQuotesInsideNormalString tests not replacing special quotes inside a normal string.
func TestShouldNotReplaceSpecialQuotesInsideNormalString(t *testing.T) {
	t.Parallel()

	assertRepair(t, "\"Rounded “ quote\"", "\"Rounded “ quote\"")
	assertRepair(t, "'Rounded “ quote'", "\"Rounded “ quote\"")
	assertRepair(t, "\"Rounded ’ quote\"", "\"Rounded ’ quote\"")
	assertRepair(t, "'Rounded ’ quote'", "\"Rounded ’ quote\"")
	assertRepair(t, "'Double \\\" quote'", "\"Double \\\" quote\"")
}

// TestShouldNotCrashWhenRepairingQuotes tests not crashing when repairing quotes in JSON.
func TestShouldNotCrashWhenRepairingQuotes(t *testing.T) {
	t.Parallel()

	assertRepair(t, "{pattern: '’'}", "{\"pattern\": \"’\"}")
}

// TestShouldLeaveStringContentUntouched tests leaving string content untouched in JSON.
func TestShouldLeaveStringContentUntouched(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, `"{a:b}"`)
}

// TestShouldAddRemoveEscapeCharacters tests adding and removing escape characters in JSON strings.
func TestShouldAddRemoveEscapeCharacters(t *testing.T) {
	t.Parallel()

	assertRepair(t, `"foo'bar"`, `"foo'bar"`)
	assertRepair(t, `"foo\"bar"`, `"foo\"bar"`)
	assertRepair(t, `'foo"bar'`, `"foo\"bar"`)
	assertRepair(t, `'foo\'bar'`, `"foo'bar"`)
	assertRepair(t, `"foo\'bar"`, `"foo'bar"`)
	assertRepair(t, `"\a"`, `"a"`)
	assertRepair(t, `\"foo\"`, `"foo"`)
	assertRepair(t, `\'foo\'`, `"foo"`)
	assertRepair(t, "\"first\\\nsecond\"", `"first\nsecond"`)
}

// TestShouldRepairMissingObjectValue tests repairing missing object values in JSON.
func TestShouldRepairMissingObjectValue(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{"a":}`, `{"a":null}`)
	assertRepair(t, `{"a":,"b":2}`, `{"a":null,"b":2}`)
	assertRepair(t, `{"a":`, `{"a":null}`)
}

// TestShouldRepairUndefinedValues tests repairing undefined values in JSON.
func TestShouldRepairUndefinedValues(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{"a":undefined}`, `{"a":null}`)
	assertRepair(t, `[undefined]`, `[null]`)
	assertRepair(t, `undefined`, `null`)
}

// TestShouldEscapeUnescapedControlCharacters tests escaping unescaped control characters in JSON strings.
func TestShouldEscapeUnescapedControlCharacters(t *testing.T) {
	t.Parallel()

	assertRepair(t, "\"hello\bworld\"", `"hello\bworld"`)
	assertRepair(t, "\"hello\fworld\"", `"hello\fworld"`)
	assertRepair(t, "\"hello\nworld\"", `"hello\nworld"`)
	assertRepair(t, "\"hello\rworld\"", `"hello\rworld"`)
	assertRepair(t, "\"hello\tworld\"", `"hello\tworld"`)
	assertRepair(t, "{\"key\nafter\": \"foo\"}", `{"key\nafter": "foo"}`)
	assertRepair(t, "[\"hello\nworld\"]", `["hello\nworld"]`)
	assertRepair(t, "[\"hello\nworld\"  ]", `["hello\nworld"  ]`)
	assertRepair(t, "[\"hello\nworld\"\n]", "[\"hello\\nworld\"\n]")
}

// TestShouldEscapeUnescapedDoubleQuotes tests escaping unescaped double quotes in JSON strings.
func TestShouldEscapeUnescapedDoubleQuotes(t *testing.T) {
	t.Parallel()

	assertRepair(t, `"The TV has a 24" screen"`, `"The TV has a 24\" screen"`)
	assertRepair(t, `{"key": "apple "bee" carrot"}`, `{"key": "apple \"bee\" carrot"}`)
	assertRepairEqual(t, `[",",":"]`)
	assertRepair(t, `["a" 2]`, `["a", 2]`)
	assertRepair(t, `["a" 2`, `["a", 2]`)
	assertRepair(t, `["," 2`, `[",", 2]`)
}

// TestShouldReplaceSpecialWhiteSpaceCharacters tests replacing special white space characters in JSON strings.
func TestShouldReplaceSpecialWhiteSpaceCharacters(t *testing.T) {
	t.Parallel()

	assertRepair(t, "{\"a\":\u00a0\"foo\u00a0bar\"}", "{\"a\": \"foo\u00a0bar\"}")
	assertRepair(t, "{\"a\":\u180e\"foo\"}", `{"a": "foo"}`)
	assertRepair(t, "{\"a\":\u200b\"foo\"}", `{"a": "foo"}`)
	assertRepair(t, "{\"a\":\u202f\"foo\"}", `{"a": "foo"}`)
	assertRepair(t, "{\"a\":\u205f\"foo\"}", `{"a": "foo"}`)
	assertRepair(t, "{\"a\":\u3000\"foo\"}", `{"a": "foo"}`)
	assertRepair(t, "{\"a\":\ufeff\"foo\"}", `{"a": "foo"}`)
}

// TestShouldReplaceNonNormalizedLeftRightQuotes tests replacing non-normalized left/right quotes in JSON strings.
func TestShouldReplaceNonNormalizedLeftRightQuotes(t *testing.T) {
	t.Parallel()

	assertRepair(t, "\u2018foo\u2019", `"foo"`)
	assertRepair(t, "\u201Cfoo\u201D", `"foo"`)
	assertRepair(t, "\u0060foo\u00B4", `"foo"`)
	assertRepair(t, "\u0060foo'", `"foo"`)
	assertRepair(t, "\u0060foo'", `"foo"`)
}

// TestShouldRemoveBlockComments tests removing block comments from JSON strings.
func TestShouldRemoveBlockComments(t *testing.T) {
	t.Parallel()

	assertRepair(t, "/* foo */ {}", " {}")
	assertRepair(t, "{} /* foo */ ", "{}  ")
	assertRepair(t, "{} /* foo ", "{} ")
	assertRepair(t, "\n/* foo */\n{}", "\n\n{}")
	assertRepair(t, `{"a":"foo",/*hello*/"b":"bar"}`, `{"a":"foo","b":"bar"}`)
	assertRepair(t, `{"flag":/*boolean*/true}`, `{"flag":true}`)
}

// TestShouldRemoveLineComments tests removing line comments in JSON.
func TestShouldRemoveLineComments(t *testing.T) {
	t.Parallel()

	assertRepair(t, "{} // comment", "{} ")
	assertRepair(t, "{\n\"a\":\"foo\",//hello\n\"b\":\"bar\"\n}", "{\n\"a\":\"foo\",\n\"b\":\"bar\"\n}")
}

// TestShouldNotRemoveCommentsInsideString tests not removing comments inside a string in JSON.
func TestShouldNotRemoveCommentsInsideString(t *testing.T) {
	t.Parallel()

	assertRepairEqual(t, `"/* foo */"`)
}

// TestShouldRemoveCommentsAfterStringContainingDelimiter tests removing comments after a string containing a delimiter.
func TestShouldRemoveCommentsAfterStringContainingDelimiter(t *testing.T) {
	t.Parallel()

	assertRepair(t, `["a"/* foo */]`, `["a"]`)
	assertRepair(t, `["(a)"/* foo */]`, `["(a)"]`)
	assertRepair(t, `["a]"/* foo */]`, `["a]"]`)
	assertRepair(t, `{"a":"b"/* foo */}`, `{"a":"b"}`)
	assertRepair(t, `{"a":"(b)"/* foo */}`, `{"a":"(b)"}`)
}

// TestShouldStripJSONPNotation tests stripping JSONP notation in JSON.
func TestShouldStripJSONPNotation(t *testing.T) {
	t.Parallel()

	// matching
	assertRepair(t, "callback_123({});", "{}")
	assertRepair(t, "callback_123\u00a0({});", "{}")
	assertRepair(t, "callback_123([]);", "[]")
	assertRepair(t, "callback_123(2);", "2")
	assertRepair(t, `callback_123("foo");`, `"foo"`)
	assertRepair(t, "callback_123(null);", "null")
	assertRepair(t, "callback_123(true);", "true")
	assertRepair(t, "callback_123(false);", "false")
	assertRepair(t, "callback({})", "{}")
	assertRepair(t, "/* foo bar */ callback_123 ({})", " {}")
	assertRepair(t, "/* foo bar */ callback_123 ({})", " {}")
	assertRepair(t, "/* foo bar */\ncallback_123({})", "\n{}")
	assertRepair(t, "/* foo bar */ callback_123 (  {}  )", "   {}  ")
	assertRepair(t, "  /* foo bar */   callback_123({});  ", "     {}  ")
	assertRepair(t, "\n/* foo\nbar */\ncallback_123 ({});\n\n", "\n\n{}\n\n")
	// non-matching
	assertRepairFailureExact(t, `callback {}`, `unexpected character "{"`, 9)
}

func TestShouldPropagateJSONPValueError(t *testing.T) {
	t.Parallel()

	assertRepairFailureExact(t, `callback({"a":"\uZZZ"});`, `invalid unicode character "\\uZZZ"`, 15)
}

// TestShouldRepairEscapedStringContents tests repairing escaped string contents in JSON strings.
func TestShouldRepairEscapedStringContents(t *testing.T) {
	t.Parallel()

	assertRepair(t, `\"hello world\"`, `"hello world"`)
	assertRepair(t, `\"hello world\`, `"hello world"`)
	assertRepair(t, `\"hello \\"world\\"\"`, `"hello \"world\""`)
	assertRepair(t, `[\"hello \\"world\\"\"]`, `["hello \"world\""]`)
	assertRepair(t, `{\"stringified\": \"hello \\"world\\"\"}`, `{"stringified": "hello \"world\""}`)

	// the following is a bit weird but comes close to the most likely intention
	// assertRepair(t, `[\"hello\, \"world\"]`, `["hello", "world"]`)

	// the following is sort of invalid: the end quote should be escaped too,
	// but the fixed result is most likely what you want in the end
	assertRepair(t, `\"hello"`, `"hello"`)
}

// TestShouldStripLeadingCommaFromArray tests stripping a leading comma from JSON arrays.
func TestShouldStripLeadingCommaFromArray(t *testing.T) {
	t.Parallel()

	assertRepair(t, `[1,2,3]`, `[1,2,3]`)
	assertRepair(t, `[/* a */,/* b */1,2,3]`, `[1,2,3]`)
	assertRepair(t, `[ , 1,2,3]`, `[  1,2,3]`)
	assertRepair(t, `[ , 1,2,3]`, `[  1,2,3]`)
}

// TestShouldStripLeadingCommaFromObject tests stripping a leading comma from an object in JSON strings.
func TestShouldStripLeadingCommaFromObject(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{,"message": "hi"}`, `{"message": "hi"}`)
	assertRepair(t, `{/* a */,/* b */"message": "hi"}`, `{"message": "hi"}`)
	assertRepair(t, `{ ,"message": "hi"}`, `{ "message": "hi"}`)
	assertRepair(t, `{, "message": "hi"}`, `{ "message": "hi"}`)
}

// TestShouldStripTrailingCommasFromArray tests stripping trailing commas from JSON arrays.
func TestShouldStripTrailingCommasFromArray(t *testing.T) {
	t.Parallel()

	assertRepair(t, "[1,2,3,]", "[1,2,3]")
	assertRepair(t, "[1,2,3,\n]", "[1,2,3\n]")
	assertRepair(t, "[1,2,3,  \n  ]", "[1,2,3  \n  ]")
	assertRepair(t, "[1,2,3,/*foo*/]", "[1,2,3]")
	assertRepair(t, "{\"array\":[1,2,3,]}", "{\"array\":[1,2,3]}")
	// not matching: inside a string
	assertRepair(t, "\"[1,2,3,]\"", "\"[1,2,3,]\"")
}

// TestShouldStripTrailingCommasFromObject tests stripping trailing commas from JSON objects.
func TestShouldStripTrailingCommasFromObject(t *testing.T) {
	t.Parallel()

	assertRepair(t, "{\"a\":2,}", "{\"a\":2}")
	assertRepair(t, "{\"a\":2  ,  }", "{\"a\":2    }")
	assertRepair(t, "{\"a\":2  , \n }", "{\"a\":2   \n }")
	assertRepair(t, "{\"a\":2/*foo*/,/*foo*/}", "{\"a\":2}")
	assertRepair(t, "{},", "{}")
	// not matching: inside a string
	assertRepair(t, "\"{a:2,}\"", "\"{a:2,}\"")
}

// TestShouldStripTrailingCommaAtEnd tests stripping a trailing comma at the end of JSON.
func TestShouldStripTrailingCommaAtEnd(t *testing.T) {
	t.Parallel()

	assertRepair(t, "4,", "4")
	assertRepair(t, "4 ,", "4 ")
	assertRepair(t, "4 , ", "4  ")
	assertRepair(t, "{\"a\":2},", "{\"a\":2}")
	assertRepair(t, "[1,2,3],", "[1,2,3]")
}

// TestShouldAddMissingClosingBraceForObject tests adding a missing closing brace for JSON objects.
func TestShouldAddMissingClosingBraceForObject(t *testing.T) {
	t.Parallel()

	assertRepair(t, "{", "{}")
	assertRepair(t, "{\"a\":2", "{\"a\":2}")
	assertRepair(t, "{\"a\":2,", "{\"a\":2}")
	assertRepair(t, "{\"a\":{\"b\":2}", "{\"a\":{\"b\":2}}")
	assertRepair(t, "{\n  \"a\":{\"b\":2\n}", "{\n  \"a\":{\"b\":2\n}}")
	assertRepair(t, "[{\"b\":2]", "[{\"b\":2}]")
	assertRepair(t, "[{\"b\":2\n]", "[{\"b\":2}\n]")
	assertRepair(t, "[{\"i\":1{\"i\":2}]", "[{\"i\":1},{\"i\":2}]")
	assertRepair(t, "[{\"i\":1,{\"i\":2}]", "[{\"i\":1},{\"i\":2}]")
}

// TestShouldRemoveRedundantClosingBracketForObject tests removing a redundant closing bracket for JSON objects.
func TestShouldRemoveRedundantClosingBracketForObject(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{"a": 1}}`, `{"a": 1}`)
	assertRepair(t, `{"a": 1}}]}`, `{"a": 1}`)
	assertRepair(t, `{"a": 1 }  }  ]  }  `, `{"a": 1 }        `)
	assertRepair(t, `{"a":2]`, `{"a":2}`)
	assertRepair(t, `{"a":2,]`, `{"a":2}`)
	assertRepair(t, `{}}`, `{}`)
	assertRepair(t, `[2,}`, `[2]`)
	assertRepair(t, `[}`, `[]`)
	assertRepair(t, `{]`, `{}`)
}

// TestShouldAddMissingClosingBracketForArray tests adding a missing closing bracket for an array in JSON strings.
func TestShouldAddMissingClosingBracketForArray(t *testing.T) {
	t.Parallel()

	assertRepair(t, "[", "[]")
	assertRepair(t, "[1,2,3", "[1,2,3]")
	assertRepair(t, "[1,2,3,", "[1,2,3]")
	assertRepair(t, "[[1,2,3,", "[[1,2,3]]")
	assertRepair(t, "{\n\"values\":[1,2,3\n}", "{\n\"values\":[1,2,3]\n}")
	assertRepair(t, "{\n\"values\":[1,2,3\n", "{\n\"values\":[1,2,3]}\n")
}

// TestShouldStripMongoDBDataTypes tests stripping MongoDB data types in JSON.
func TestShouldStripMongoDBDataTypes(t *testing.T) {
	t.Parallel()

	// simple
	assertRepair(t, `NumberLong("2")`, `"2"`)
	assertRepair(t, `{"_id":ObjectId("123")}`, `{"_id":"123"}`)
	// extensive
	mongoDocument := `
		{
			"_id" : ObjectId("123"),
			"isoDate" : ISODate("2012-12-19T06:01:17.171Z"),
			"regularNumber" : 67,
			"long" : NumberLong("2"),
			"long2" : NumberLong(2),
			"int" : NumberInt("3"),
			"int2" : NumberInt(3),
			"decimal" : NumberDecimal("4"),
			"decimal2" : NumberDecimal(4)
		}`
	expectedJSON := `
		{
			"_id" : "123",
			"isoDate" : "2012-12-19T06:01:17.171Z",
			"regularNumber" : 67,
			"long" : "2",
			"long2" : 2,
			"int" : "3",
			"int2" : 3,
			"decimal" : "4",
			"decimal2" : 4
		}`
	assertRepair(t, mongoDocument, expectedJSON)
}

// TestShouldNotMatchMongoDBLikeFunctionsInUnquotedString tests not matching MongoDB-like functions in an unquoted string.
func TestShouldNotMatchMongoDBLikeFunctionsInUnquotedString(t *testing.T) {
	t.Parallel()

	result1, err1 := Repair(`["This is C(2)", "This is F(3)]`)
	require.NoError(t, err1)
	assert.NotEmpty(t, result1)

	result2, err2 := Repair(`["This is C(2)", This is F(3)]`)
	require.NoError(t, err2)
	assert.NotEmpty(t, result2)
}

// TestShouldReplacePythonConstants tests replacing Python constants (None, True, False) in JSON.
func TestShouldReplacePythonConstants(t *testing.T) {
	t.Parallel()

	assertRepair(t, `True`, `true`)
	assertRepair(t, `False`, `false`)
	assertRepair(t, `None`, `null`)
}

// TestShouldNotParseKeywordPrefixesAsLiterals tests keyword-like symbols remain strings.
func TestShouldNotParseKeywordPrefixesAsLiterals(t *testing.T) {
	t.Parallel()

	assertRepair(t, `trueValue`, `"trueValue"`)
	assertRepair(t, `falsehood`, `"falsehood"`)
	assertRepair(t, `nullValue`, `"nullValue"`)
	assertRepair(t, `NoneType`, `"NoneType"`)
	assertRepair(t, `{value: TrueValue}`, `{"value": "TrueValue"}`)
	assertRepair(t, `[nullValue,falsehood]`, `["nullValue","falsehood"]`)
}

// TestShouldTurnUnknownSymbolsIntoString tests turning unknown symbols into a string in JSON strings.
func TestShouldTurnUnknownSymbolsIntoString(t *testing.T) {
	t.Parallel()

	assertRepair(t, "foo", `"foo"`)
	assertRepair(t, "[1,foo,4]", `[1,"foo",4]`)
	assertRepair(t, "{foo: bar}", `{"foo": "bar"}`)

	assertRepair(t, "foo 2 bar", `"foo 2 bar"`)
	assertRepair(t, "{greeting: hello world}", `{"greeting": "hello world"}`)
	assertRepair(t, "{greeting: hello world\nnext: \"line\"}", "{\"greeting\": \"hello world\",\n\"next\": \"line\"}")
	assertRepair(t, "{greeting: hello world!}", `{"greeting": "hello world!"}`)
}

// TestShouldTurnInvalidNumbersIntoStrings tests turning invalid numbers into strings in JSON.
func TestShouldTurnInvalidNumbersIntoStrings(t *testing.T) {
	t.Parallel()

	assertRepair(t, `ES2020`, `"ES2020"`)
	assertRepair(t, `0.0.1`, `"0.0.1"`)
	assertRepair(t, `746de9ad-d4ff-4c66-97d7-00a92ad46967`, `"746de9ad-d4ff-4c66-97d7-00a92ad46967"`)
	assertRepair(t, `234..5`, `"234..5"`)
	assertRepair(t, `-x`, `"-x"`)
	assertRepair(t, `[0.0.1,2]`, `["0.0.1",2]`)      // test delimiter for numerics
	assertRepair(t, `[2 0.0.1 2]`, `[2, "0.0.1 2"]`) // note: currently spaces delimit numbers, but don't delimit unquoted strings
	assertRepair(t, `2e3.4`, `"2e3.4"`)
	assertRepair(t, `00.`, `"00."`)
	assertRepair(t, `e`, `"e"`)
	assertRepair(t, `[e],`, `["e"]`)
	assertRepair(t, `[e5],`, `["e5"]`)
	assertRepair(t, `[-e5],`, `["-e5"]`)
	assertRepair(t, `{"k": e},`, `{"k": "e"}`)
	assertRepair(t, `[05e]`, `["05e"]`)
}

// TestShouldRepairNumbersMissingAZero tests adding the zero that is missing
// before or after a dot.
func TestShouldRepairNumbersMissingAZero(t *testing.T) {
	t.Parallel()

	assertRepair(t, `.3`, `0.3`)
	assertRepair(t, `-.3`, `-0.3`)
	assertRepair(t, `.`, `0.0`)
	assertRepair(t, `[.5, -.25]`, `[0.5, -0.25]`)
	assertRepair(t, `{"a": .5}`, `{"a": 0.5}`)
}

// TestShouldRepairRegularExpressions tests repairing regular expressions in JSON.
func TestShouldRepairRegularExpressions(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{regex: /standalone-styles.css/}`, `{"regex": "/standalone-styles.css/"}`)
	assertRepair(t, `{regex: /standalone-styles.css/gi}`, `{"regex": "/standalone-styles.css/gi"}`)
	assertRepair(t, `{regex: /[/]/g}`, `{"regex": "/[/]/g"}`)
	assertRepair(t, `{regex: /with escape char \/ [a-z]_/}`, `{"regex": "/with escape char \\/ [a-z]_/"}`)
	assertRepair(t, `/[a-z]_/`, `"/[a-z]_/"`)
	// with escape char
	assertRepair(t, `/\\/`, `"/\\\\/"`)
}

// TestShouldEscapeQuotesInRepairedRegularExpressions tests XSS prevention in regex repair.
// See https://github.com/josdejong/jsonrepair/issues/150
func TestShouldEscapeQuotesInRepairedRegularExpressions(t *testing.T) {
	t.Parallel()

	repaired, err := Repair(`/foo"; console.log(-1); "/`)
	require.NoError(t, err)
	assert.Equal(t, `"/foo\"; console.log(-1); \"/"`, repaired)

	var decodedRegex string
	require.NoError(t, json.Unmarshal([]byte(repaired), &decodedRegex))
	assert.Equal(t, `/foo"; console.log(-1); "/`, decodedRegex)
}

// TestShouldConcatenateStrings tests concatenating strings in JSON strings.
func TestShouldConcatenateStrings(t *testing.T) {
	t.Parallel()

	assertRepair(t, `"hello" + " world"`, `"hello world"`)
	assertRepair(t, "\"hello\" +\n \" world\"", `"hello world"`)
	assertRepair(t, `"a"+"b"+"c"`, `"abc"`)
	assertRepair(t, `"hello" + /*comment*/ " world"`, `"hello world"`)
	assertRepair(t, "{\n  \"greeting\": 'hello' +\n 'world'\n}", "{\n  \"greeting\": \"helloworld\"\n}")
	assertRepair(t, `"hello" + "" + " world"`, `"hello world"`)

	assertRepair(t, "\"hello +\n \" world\"", `"hello world"`)
	assertRepair(t, `"hello +`, `"hello"`)
	assertRepair(t, `["hello +]`, `["hello"]`)
}

// TestShouldRepairMissingCommaBetweenArrayItems tests repairing missing commas between array items in JSON.
func TestShouldRepairMissingCommaBetweenArrayItems(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{"array": [{}{}]}`, `{"array": [{},{}]}`)
	assertRepair(t, `{"array": [{} {}]}`, `{"array": [{}, {}]}`)
	assertRepair(t, `{"array": [{}`+"\n"+`{}]}`, "{\"array\": [{},\n"+`{}]}`)
	assertRepair(t, `{"array": [`+"\n"+`{}`+"\n"+`{}`+"\n"+`]}`, "{\"array\": [\n"+`{},`+"\n"+`{}`+"\n"+`]}`)
	assertRepair(t, `{"array": [`+"\n"+`1`+"\n"+`2`+"\n"+`]}`, "{\"array\": [\n"+`1,`+"\n"+`2`+"\n"+`]}`)
	assertRepair(t, `{"array": [`+"\n"+`"a"`+"\n"+`"b"`+"\n"+`]}`, "{\"array\": [\n"+`"a",`+"\n"+`"b"`+"\n"+`]}`)
	// should leave normal array as is
	assertRepairEqual(t, "[\n{},\n{}\n]")
}

// TestShouldRepairMissingCommaBetweenObjectProperties tests repairing missing commas between object properties in JSON.
func TestShouldRepairMissingCommaBetweenObjectProperties(t *testing.T) {
	t.Parallel()

	assertRepair(t, "{\"a\":2\n\"b\":3\n}", "{\"a\":2,\n\"b\":3\n}")
	assertRepair(t, "{\"a\":2\n\"b\":3\nc:4}", "{\"a\":2,\n\"b\":3,\n\"c\":4}")
	assertRepair(t, "{\n  \"firstName\": \"John\"\n  lastName: Smith", "{\n  \"firstName\": \"John\",\n  \"lastName\": \"Smith\"}")
	assertRepair(t, "{\n  \"firstName\": \"John\" /* comment */ \n  lastName: Smith", "{\n  \"firstName\": \"John\",  \n  \"lastName\": \"Smith\"}")
	// verify parsing a comma after a return (since in parseString we stop at a return)
	assertRepair(t, "{\n  \"firstName\": \"John\"\n  ,  lastName: Smith", "{\n  \"firstName\": \"John\",\n  \"lastName\": \"Smith\"}")
}

// TestShouldRepairNumbersAtEnd tests repairing numbers at the end of JSON.
func TestShouldRepairNumbersAtEnd(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{"a":2.}`, `{"a":2.0}`)
	assertRepair(t, `{"a":2e}`, `{"a":2e0}`)
	assertRepair(t, `{"a":2e-}`, `{"a":2e-0}`)
	assertRepair(t, `{"a":-}`, `{"a":-0}`)
	assertRepair(t, `[2e,]`, `[2e0]`)
	assertRepair(t, `[2e `, `[2e0] `) // spaces delimit numbers
	assertRepair(t, `[-,]`, `[-0]`)
}

// TestShouldRepairMissingColon tests repairing a missing colon in JSON objects.
func TestShouldRepairMissingColon(t *testing.T) {
	t.Parallel()

	assertRepair(t, `{"a" "b"}`, `{"a": "b"}`)
	assertRepair(t, `{"a" 2}`, `{"a": 2}`)
	assertRepair(t, `{"a" true}`, `{"a": true}`)
	assertRepair(t, `{"a" false}`, `{"a": false}`)
	assertRepair(t, `{"a" null}`, `{"a": null}`)
	assertRepair(t, `{"a"2}`, `{"a":2}`)
	assertRepair(t, "{\n\"a\" \"b\"\n}", "{\n\"a\": \"b\"\n}")
	assertRepair(t, `{"a" 'b'}`, `{"a": "b"}`)
	assertRepair(t, `{'a' 'b'}`, `{"a": "b"}`)
	assertRepair(t, `{“a” “b”}`, `{"a": "b"}`)
	assertRepair(t, `{a 'b'}`, `{"a": "b"}`)
	assertRepair(t, `{a “b”}`, `{"a": "b"}`)
}

// TestShouldRepairCombinationOfMissingChars tests repairing a combination of missing characters.
func TestShouldRepairCombinationOfMissingChars(t *testing.T) {
	t.Parallel()

	assertRepair(t, "{\"array\": [\na\nb\n]}", "{\"array\": [\n\"a\",\n\"b\"\n]}")
	assertRepair(t, "1\n2", "[\n1,\n2\n]")
	assertRepair(t, "[a,b\nc]", "[\"a\",\"b\",\n\"c\"]")
}

func TestShouldRepairMixedParserModes(t *testing.T) {
	t.Parallel()

	input := "```json\n{items: [1 2], text: 'hello' + \" world\", regex: /foo/i}\n```"
	expected := "\n{\"items\": [1, 2], \"text\": \"hello world\", \"regex\": \"/foo/i\"}\n"
	assertRepair(t, input, expected)
}

// TestShouldRepairNewlineSeparatedJSON tests repairing newline separated JSON.
func TestShouldRepairNewlineSeparatedJSON(t *testing.T) {
	t.Parallel()

	text := "/* 1 */\n{}\n\n/* 2 */\n{}\n\n/* 3 */\n{}\n"
	expected := "[\n\n{},\n\n\n{},\n\n\n{}\n\n]"
	assertRepair(t, text, expected)

	textWithCommas := "/* 1 */\n{},\n\n/* 2 */\n{},\n\n/* 3 */\n{}\n"
	expectedWithCommas := "[\n\n{},\n\n\n{},\n\n\n{}\n\n]"
	assertRepair(t, textWithCommas, expectedWithCommas)

	textWithTrailingComma := "/* 1 */\n{},\n\n/* 2 */\n{},\n\n/* 3 */\n{},\n"
	expectedWithTrailingComma := "[\n\n{},\n\n\n{},\n\n\n{}\n\n]"
	assertRepair(t, textWithTrailingComma, expectedWithTrailingComma)
}

// TestShouldRepairCommaSeparatedList tests repairing a comma separated list.
func TestShouldRepairCommaSeparatedList(t *testing.T) {
	t.Parallel()

	assertRepair(t, "1,2,3", "[\n1,2,3\n]")
	assertRepair(t, "1,2,3,", "[\n1,2,3\n]")
	assertRepair(t, "1\n2\n3", "[\n1,\n2,\n3\n]")
	assertRepair(t, "1\n2\n", "[\n1,\n2\n\n]")
	assertRepair(t, "a\nb", "[\n\"a\",\n\"b\"\n]")
	assertRepair(t, "a,b", "[\n\"a\",\"b\"\n]")
}

// TestShouldRepairNumberWithLeadingZero tests repairing numbers with leading zeros.
func TestShouldRepairNumberWithLeadingZero(t *testing.T) {
	t.Parallel()

	assertRepair(t, `0789`, `"0789"`)
	assertRepair(t, `000789`, `"000789"`)
	assertRepair(t, `001.2`, `"001.2"`)
	assertRepair(t, `002e3`, `"002e3"`)
	assertRepair(t, `[0789]`, `["0789"]`)
	assertRepair(t, `{value:0789}`, `{"value":"0789"}`)
	assertRepair(t, `-0789`, `"-0789"`)
	assertRepair(t, `[-0789]`, `["-0789"]`)
	assertRepair(t, `{value:-0789}`, `{"value":"-0789"}`)
}

// TestShouldStripMarkdownFencedCodeBlocks tests stripping Markdown fenced code blocks.
func TestShouldStripMarkdownFencedCodeBlocks(t *testing.T) {
	t.Parallel()

	assertRepair(t, "```\n{\"a\":\"b\"}\n```", "\n{\"a\":\"b\"}\n")
	assertRepair(t, "```json\n{\"a\":\"b\"}\n```", "\n{\"a\":\"b\"}\n")
	assertRepair(t, "```\n{\"a\":\"b\"}\n", "\n{\"a\":\"b\"}\n")
	assertRepair(t, "\n{\"a\":\"b\"}\n```", "\n{\"a\":\"b\"}\n")
	assertRepair(t, "```{\"a\":\"b\"}```", "{\"a\":\"b\"}")
	assertRepair(t, "```\n[1,2,3]\n```", "\n[1,2,3]\n")
	assertRepair(t, "```python\n{\"a\":\"b\"}\n```", "\n{\"a\":\"b\"}\n")
	assertRepair(t, "```json\u00a0\n{\"a\":\"b\"}\n```", " \n{\"a\":\"b\"}\n")
	assertRepair(t, "\n ```json\n{\"a\":\"b\"}\n```\n  ", "\n \n{\"a\":\"b\"}\n\n  ")
}

// TestShouldStripInvalidMarkdownFencedCodeBlocks tests stripping invalid Markdown fenced code blocks.
func TestShouldStripInvalidMarkdownFencedCodeBlocks(t *testing.T) {
	t.Parallel()

	assertRepair(t, "[```\n{\"a\":\"b\"}\n```]", "\n{\"a\":\"b\"}\n")
	assertRepair(t, "[```json\n{\"a\":\"b\"}\n```]", "\n{\"a\":\"b\"}\n")

	assertRepair(t, "{```\n{\"a\":\"b\"}\n```}", "\n{\"a\":\"b\"}\n")
	assertRepair(t, "{```json\n{\"a\":\"b\"}\n```}", "\n{\"a\":\"b\"}\n")
}

// TestShouldThrowExceptionForNonRepairableIssues tests error handling for non-repairable JSON issues.
// Updated to match TypeScript version behavior precisely
func TestShouldThrowExceptionForNonRepairableIssues(t *testing.T) {
	t.Parallel()

	// Precise matches with TypeScript version error messages and positions
	assertRepairFailureExact(t, "", "unexpected end of json string", 0)
	assertRepairFailureExact(t, `{"a",`, "colon expected", 4)
	assertRepairFailureExact(t, `{:2}`, "object key expected", 1)
	assertRepairFailureExact(t, `{"a":2}{}`, `unexpected character "{"`, 7)
	assertRepairFailureExact(t, `{"a" ]`, "colon expected", 5)
	assertRepairFailureExact(t, `{"a":2}foo`, `unexpected character "f"`, 7)
	assertRepairFailureExact(t, `foo [`, `unexpected character "["`, 4)
	assertRepairFailureExact(t, `"\u26"`, `invalid unicode character "\\u26""`, 1)
	assertRepairFailureExact(t, `"\uZ000"`, `invalid unicode character "\\uZ000"`, 1)
	assertRepairFailureExact(t, `"\uZ000`, `invalid unicode character "\\uZ000"`, 1)
	assertRepairFailureExact(t, "\"abc\u0000\"", `invalid character "\\u0000"`, 4)
	assertRepairFailureExact(t, "\"abc\u001f\"", `invalid character "\\u001f"`, 4)
}

func TestErrorMethods(t *testing.T) {
	t.Parallel()

	underlying := ErrUnexpectedCharacter
	tests := []struct {
		name       string
		err        *Error
		wantString string
		wantErr    error
	}{
		{
			name:       "with underlying error",
			err:        &Error{Message: "parse failed", Position: 12, Err: underlying},
			wantString: "parse failed at position 12: unexpected character",
			wantErr:    underlying,
		},
		{
			name:       "without underlying error",
			err:        &Error{Message: "parse failed", Position: 12},
			wantString: "parse failed at position 12",
			wantErr:    nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, tc.wantString, tc.err.Error())
			if tc.wantErr == nil {
				assert.Nil(t, tc.err.Unwrap())
			} else {
				assert.Same(t, tc.wantErr, tc.err.Unwrap())
			}
		})
	}
}

func TestErrorConstructors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		build        func() *Error
		wantMessage  string
		wantPosition int
		wantErr      error
	}{
		{
			name:         "unexpected end",
			build:        func() *Error { return newUnexpectedEndError(1) },
			wantMessage:  ErrUnexpectedEnd.Error(),
			wantPosition: 1,
			wantErr:      ErrUnexpectedEnd,
		},
		{
			name:         "object key expected",
			build:        func() *Error { return newObjectKeyExpectedError(2) },
			wantMessage:  ErrObjectKeyExpected.Error(),
			wantPosition: 2,
			wantErr:      ErrObjectKeyExpected,
		},
		{
			name:         "colon expected",
			build:        func() *Error { return newColonExpectedError(3) },
			wantMessage:  ErrColonExpected.Error(),
			wantPosition: 3,
			wantErr:      ErrColonExpected,
		},
		{
			name:         "unexpected character",
			build:        func() *Error { return newUnexpectedCharacterError(`unexpected character "x"`, 4) },
			wantMessage:  `unexpected character "x"`,
			wantPosition: 4,
			wantErr:      ErrUnexpectedCharacter,
		},
		{
			name:         "invalid unicode",
			build:        func() *Error { return newInvalidUnicodeError(`invalid unicode character "\\u1234"`, 5) },
			wantMessage:  `invalid unicode character "\\u1234"`,
			wantPosition: 5,
			wantErr:      ErrInvalidUnicode,
		},
		{
			name:         "invalid character",
			build:        func() *Error { return newInvalidCharacterError(`invalid character "\\u0000"`, 6) },
			wantMessage:  `invalid character "\\u0000"`,
			wantPosition: 6,
			wantErr:      ErrInvalidCharacter,
		},
		{
			name:         "maximum nesting depth",
			build:        func() *Error { return newMaxDepthExceededError(7) },
			wantMessage:  ErrMaxDepthExceeded.Error(),
			wantPosition: 7,
			wantErr:      ErrMaxDepthExceeded,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := tc.build()

			assert.Equal(t, tc.wantMessage, got.Message)
			assert.Equal(t, tc.wantPosition, got.Position)
			assert.Same(t, tc.wantErr, got.Err)
		})
	}
}

func TestRepairReturnsStructuredSentinelErrors(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name         string
		input        string
		wantSentinel error
		wantMessage  string
		wantPosition int
	}{
		{
			name:         "unexpected end",
			input:        "",
			wantSentinel: ErrUnexpectedEnd,
			wantMessage:  "unexpected end of json string",
			wantPosition: 0,
		},
		{
			name:         "delimiter without value",
			input:        ",",
			wantSentinel: ErrUnexpectedEnd,
			wantMessage:  "unexpected end of json string",
			wantPosition: 1,
		},
		{
			name:         "object key expected",
			input:        `{:2}`,
			wantSentinel: ErrObjectKeyExpected,
			wantMessage:  "object key expected",
			wantPosition: 1,
		},
		{
			name:         "colon expected",
			input:        `{"a",`,
			wantSentinel: ErrColonExpected,
			wantMessage:  "colon expected",
			wantPosition: 4,
		},
		{
			name:         "invalid character",
			input:        "\"abc\u0000\"",
			wantSentinel: ErrInvalidCharacter,
			wantMessage:  `invalid character "\\u0000"`,
			wantPosition: 4,
		},
		{
			name:         "unexpected character",
			input:        `{"a":2}foo`,
			wantSentinel: ErrUnexpectedCharacter,
			wantMessage:  `unexpected character "f"`,
			wantPosition: 7,
		},
		{
			name:         "invalid unicode",
			input:        `"\uZ000"`,
			wantSentinel: ErrInvalidUnicode,
			wantMessage:  `invalid unicode character "\\uZ000"`,
			wantPosition: 1,
		},
		{
			name:         "array value invalid unicode",
			input:        `["\uZ000"]`,
			wantSentinel: ErrInvalidUnicode,
			wantMessage:  `invalid unicode character "\\uZ000"`,
			wantPosition: 2,
		},
		{
			name:         "object key invalid unicode",
			input:        `{"\uZ000":1}`,
			wantSentinel: ErrInvalidUnicode,
			wantMessage:  `invalid unicode character "\\uZ000"`,
			wantPosition: 2,
		},
		{
			name:         "object value invalid unicode",
			input:        `{"a":"\uZ000"}`,
			wantSentinel: ErrInvalidUnicode,
			wantMessage:  `invalid unicode character "\\uZ000"`,
			wantPosition: 6,
		},
		{
			name:         "file path invalid unicode",
			input:        `{"path":"C:\users\u-ooo"}`,
			wantSentinel: ErrInvalidUnicode,
			wantMessage:  `invalid unicode character "\\u-ooo"`,
			wantPosition: 17,
		},
		{
			name:         "newline delimited invalid unicode tail",
			input:        "1\n\"\\uZ000\"",
			wantSentinel: ErrInvalidUnicode,
			wantMessage:  `invalid unicode character "\\uZ000"`,
			wantPosition: 3,
		},
		{
			name:         "concatenated string invalid unicode tail",
			input:        `"hello" + "\uZ000"`,
			wantSentinel: ErrUnexpectedCharacter,
			wantMessage:  `unexpected character "\\"`,
			wantPosition: 11,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result, err := Repair(tc.input)
			require.Error(t, err)
			assert.Empty(t, result)
			require.ErrorIs(t, err, tc.wantSentinel)

			var repairErr *Error
			require.ErrorAs(t, err, &repairErr)
			assert.Equal(t, tc.wantMessage, repairErr.Message)
			assert.Equal(t, tc.wantPosition, repairErr.Position)
			assert.Same(t, tc.wantSentinel, repairErr.Err)
			assert.Equal(t, fmt.Sprintf("%s at position %d: %v", tc.wantMessage, tc.wantPosition, tc.wantSentinel), repairErr.Error())
			assert.Same(t, tc.wantSentinel, repairErr.Unwrap())
		})
	}
}

// assertRepairFailureExact checks that the error message and position match exactly.
func assertRepairFailureExact(t *testing.T, text, expectedErrMsg string, expectedPos int) {
	t.Helper()

	var (
		result string
		err    error
	)
	assert.NotPanics(t, func() {
		result, err = Repair(text)
	})
	require.Error(t, err)

	var repairErr *Error
	require.ErrorAs(t, err, &repairErr)
	assert.Equal(t, expectedErrMsg, repairErr.Message)
	assert.Equal(t, expectedPos, repairErr.Position)
	assert.Empty(t, result)
}

func assertRepairEqual(t *testing.T, text string) {
	t.Helper()
	result, err := Repair(text)
	require.NoError(t, err)
	assert.Equal(t, text, result)
}

func assertRepair(t *testing.T, text string, expected string) {
	t.Helper()
	result, err := Repair(text)
	require.NoError(t, err)
	assert.Equal(t, expected, result)
}

// TestShouldNotPanicOnIncompleteEscapeSymbols tests that incomplete escape symbols don't cause panic.
func TestShouldNotPanicOnIncompleteEscapeSymbols(t *testing.T) {
	t.Parallel()

	testCases := []string{
		`{"message": "hello world\`,
		`{"text": "incomplete escape\`,
		`["item1", "item2", "incomplete\`,
		`{"nested": {"value": "end with backslash\`,
	}

	for i, testCase := range testCases {
		t.Run(fmt.Sprintf("case_%d", i), func(t *testing.T) {
			t.Parallel()

			var (
				result string
				err    error
			)

			assert.NotPanics(t, func() {
				result, err = Repair(testCase)
			})
			require.NoError(t, err)
			assert.NotEmpty(t, result)
		})
	}
}

// TestBackslashEscapingFilePaths tests file path specific backslash escaping behavior
func TestBackslashEscapingFilePaths(t *testing.T) {
	t.Parallel()

	// Test case 1: File paths with drive letters - backslashes should be escaped
	assertRepair(t, `{"path": "C:\temp"}`, `{"path": "C:\\temp"}`)
	assertRepair(t, `{"path": "C:\documents\name"}`, `{"path": "C:\\documents\\name"}`)

	// Test case 2: File paths with typical directory structures
	assertRepair(t, `{"file": "d:\projects\src\main\App.java"}`, `{"file": "d:\\projects\\src\\main\\App.java"}`)

	// Test case 3: Valid JSON escapes should be preserved in non-path context
	assertRepair(t, `{"msg": "Hello\nworld"}`, `{"msg": "Hello\nworld"}`) // Valid escape preserved

	// Test case 4: Common directory patterns that trigger file path mode
	assertRepair(t, `{"dir": "\documents\data"}`, `{"dir": "\\documents\\data"}`) // Looks like path, gets escaped
}

// TestFilePathSpecificEscaping demonstrates file path specific escaping behavior.
func TestFilePathSpecificEscaping(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name     string
		input    string
		expected string
		desc     string
	}{
		{
			name:     "Windows drive path",
			input:    `{"path": "C:\Users\Documents"}`,
			expected: `{"path": "C:\\Users\\Documents"}`,
			desc:     "Drive letter patterns trigger file path mode",
		},
		{
			name:     "Single quoted Windows path",
			input:    `{"path": 'C:\Users\Documents'}`,
			expected: `{"path": "C:\\Users\\Documents"}`,
			desc:     "File path mode applies before normalizing single quotes",
		},
		{
			name:     "Smart quoted Windows path",
			input:    `{"path": “C:\Users\Documents”}`,
			expected: `{"path": "C:\\Users\\Documents"}`,
			desc:     "File path mode applies before normalizing smart quotes",
		},
		{
			name:     "Windows path with newline pattern",
			input:    `{"path": "C:\temp\newfile"}`,
			expected: `{"path": "C:\\temp\\newfile"}`,
			desc:     "Backslashes in file paths are escaped literally",
		},
		{
			name:     "Common directory names",
			input:    `{"dir": "\documents\john"}`,
			expected: `{"dir": "\\documents\\john"}`,
			desc:     "Common directory names trigger file path mode",
		},
		{
			name:     "Lowercase users path segment",
			input:    `{"path": "C:\users\name.txt"}`,
			expected: `{"path": "C:\\users\\name.txt"}`,
			desc:     `Lowercase \u path segments stay literal in file paths`,
		},
		{
			name:     "Unicode escape-like Windows path segment",
			input:    `{"path": "C:\users\u1234"}`,
			expected: `{"path": "C:\\users\\u1234"}`,
			desc:     `Unicode-looking \u path segments stay literal in file paths`,
		},
		{
			name:     "Regular JSON escapes preserved",
			input:    `{"msg": "Hello\nWorld\tTest"}`,
			expected: `{"msg": "Hello\\nWorld\\tTest"}`,
			desc:     "Backslashes are escaped when not clearly non-path",
		},
		{
			name:     "Relative Unix pattern path",
			input:    `{"path": "tmp/usr/local/bin\tool"}`,
			expected: `{"path": "tmp/usr/local/bin\\tool"}`,
			desc:     "Unix system path segments trigger file path mode in relative paths",
		},
		{
			name:     "Multiple file paths in arrays",
			input:    `{"files": ["C:\docs\file.txt", "D:\data\report.pdf"]}`,
			expected: `{"files": ["C:\\docs\\file.txt", "D:\\data\\report.pdf"]}`,
			desc:     "Multiple file paths in arrays get proper escaping",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			result, err := Repair(tc.input)
			require.NoError(t, err, "Should not error: %s", tc.desc)
			assert.Equal(t, tc.expected, result, "Failed: %s", tc.desc)
		})
	}
}

func TestSentenceLikeStringsWithBackslashesStayText(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "multiple spaces",
			input: `{"msg": "hello  world\new"}`,
			want:  `{"msg": "hello  world\new"}`,
		},
		{
			name:  "sentence punctuation",
			input: `{"msg": "See C:\temp. Please retry"}`,
			want:  `{"msg": "See C:\temp. Please retry"}`,
		},
		{
			name:  "many words",
			input: `{"msg": "one two three four five six C:\temp"}`,
			want:  `{"msg": "one two three four five six C:\temp"}`,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			assertRepair(t, tc.input, tc.want)
		})
	}
}

// ================================
// JSON ESCAPE SEQUENCE TESTS (Based on RFC 8259 / ECMA-404)
// ================================

// TestJSONStandardEscapeSequences tests escape sequence handling according to JSON standard
func TestJSONStandardEscapeSequences(t *testing.T) {
	t.Parallel()

	// Test that already properly escaped content remains unchanged
	assertRepairEqual(t, `"Simple text"`)
	assertRepairEqual(t, `{"text": "hello"}`)

	// Test control characters - should be properly escaped when unescaped
	assertRepair(t, "\"Line1\bLine2\"", `"Line1\bLine2"`) // backspace
	assertRepair(t, "\"Page1\fPage2\"", `"Page1\fPage2"`) // form feed
	assertRepair(t, "\"Line1\nLine2\"", `"Line1\nLine2"`) // newline
	assertRepair(t, "\"Line1\rLine2\"", `"Line1\rLine2"`) // carriage return
	assertRepair(t, "\"Col1\tCol2\"", `"Col1\tCol2"`)     // tab

	// Valid escape sequences should be preserved
	assertRepairEqual(t, `"Valid\nNewline"`)
	assertRepairEqual(t, `"Valid\tTab"`)
	assertRepairEqual(t, `"Valid\"Quote"`)
	assertRepairEqual(t, `"Valid\\Backslash"`)

	// Forward slash - unescaped is valid
	assertRepairEqual(t, `"/path/to/file"`) // unescaped is valid
	// Note: escaped slashes get double-escaped in current implementation
	assertRepair(t, `"\/path\/to\/file"`, `"\\/path\\/to\\/file"`) // escaped gets double-escaped

	// Single quotes should not be escaped in JSON strings
	assertRepairEqual(t, `"It's working"`)               // single quote stays as-is
	assertRepair(t, `'It\'s working'`, `"It's working"`) // convert single to double quotes, remove escape
}

// TestJSONEscapeSequencesInContext tests escape sequences in various JSON contexts
func TestJSONEscapeSequencesInContext(t *testing.T) {
	t.Parallel()

	// In object keys (with quotes) - current implementation splits these into separate key-value pairs
	assertRepair(t, `{key"with"quotes: "value"}`, `{"key":"with","quotes": "value"}`)

	// In arrays - quotes get properly escaped
	assertRepair(t, `["item"with"quotes"]`, `["item\"with\"quotes"]`)

	// Nested structures with valid escapes
	assertRepairEqual(t, `{"data": {"message": "Hello\nWorld"}}`)
	assertRepairEqual(t, `[{"text": "Line1\rLine2"}]`)
}

// TestJSONEscapeSequencesEdgeCases tests edge cases for escape sequence handling
func TestJSONEscapeSequencesEdgeCases(t *testing.T) {
	t.Parallel()

	// Already properly escaped sequences remain unchanged.
	assertRepairEqual(t, `"Double\\backslash"`)
	assertRepairEqual(t, `"Quote\"and\"quote"`)

	// Unicode escape sequences
	assertRepairEqual(t, `"\u0048\u0065\u006c\u006c\u006f"`) // "Hello" in Unicode
	assertRepairEqual(t, `"\u2605"`)                         // Star symbol

	// Invalid Unicode sequences should cause errors
	assertRepairFailureExact(t, `"\u"`, `invalid unicode character "\\u""`, 1)
	assertRepairFailureExact(t, `"\u12"`, `invalid unicode character "\\u12""`, 1)
	assertRepairFailureExact(t, `"\uXYZ"`, `invalid unicode character "\\uXYZ"`, 1)
}

// TestJSONEscapeSequenceCompliance tests compliance with JSON standard
func TestJSONEscapeSequenceCompliance(t *testing.T) {
	t.Parallel()

	// Valid JSON with all required escapes should remain unchanged
	validJSON := `{"message": "He said \"Hello\\World\"\nNext line\tTabbed"}`
	assertRepairEqual(t, validJSON)

	// Invalid JSON that needs repair (single quotes to double quotes)
	invalidJSON := `{'message': 'He said "Hello"'}`
	expectedJSON := `{"message": "He said \"Hello\""}`
	assertRepair(t, invalidJSON, expectedJSON)
}

// BenchmarkRepair benchmarks the JSON repair function across various scenarios
func BenchmarkRepair(b *testing.B) {
	testCases := []struct {
		name  string
		input string
	}{
		{"valid_json", `{"a":2.3e100,"b":"str","c":null,"d":false,"e":[1,2,3]}`},
		{"unquoted_keys", `{name: 'John', age: 30}`},
		{"missing_quotes", `["hello world]`},
		{"truncated", `{"foo":"bar`},
		{"python_constants", `{"success": True, "value": None}`},
		{"trailing_comma", `{"a":1,"b":2,}`},
		{"comments", `{"a":1,/*comment*/"b":2}`},
		{"single_quotes", `{'a':'b','c':'d'}`},
		{"nested_objects", `{"a":{"b":{"c":{"d":1}}}}`},
		{"large_array", `[1,2,3,4,5,6,7,8,9,10,11,12,13,14,15,16,17,18,19,20]`},
	}

	for _, tc := range testCases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if _, err := Repair(tc.input); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func ExampleRepair() {
	repaired, err := Repair("{name: 'John'}")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(repaired)
	// Output: {"name": "John"}
}

func ExampleRepair_truncated() {
	repaired, err := Repair(`{"foo":"bar`)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println(repaired)
	// Output: {"foo":"bar"}
}

func ExampleRepair_error() {
	_, err := Repair(`{"a":2}foo`)
	if repairErr, ok := errors.AsType[*Error](err); ok {
		fmt.Println(repairErr.Message)
		fmt.Println(repairErr.Position)
		fmt.Println(errors.Is(err, ErrUnexpectedCharacter))
	}
	// Output:
	// unexpected character "f"
	// 7
	// true
}
