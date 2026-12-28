package jsonrepair

import (
	"bytes"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// prevNonWhitespaceIndex returns the index of the last non-whitespace rune
// at or before start. Returns -1 if not found.
func prevNonWhitespaceIndex(text []rune, start int) int {
	for i := start; i >= 0; i-- {
		if !isWhitespace(text[i]) {
			return i
		}
	}
	return -1
}

// atEndOfNumber checks if the end of a number has been reached in the input text.
func atEndOfNumber(text []rune, i *int) bool {
	return *i >= len(text) || isDelimiter(text[*i]) || isWhitespace(text[*i])
}

// repairNumberEndingWithNumericSymbol repairs numbers cut off at the end.
func repairNumberEndingWithNumericSymbol(text []rune, start int, i *int, output *bytes.Buffer) {
	output.WriteString(string(text[start:*i]))
	output.WriteByte('0')
}

// stripLastOccurrence removes the last occurrence of substr from text.
// If stripRemaining is true, removes everything from the match onwards.
func stripLastOccurrence(text *bytes.Buffer, substr []byte, stripRemaining bool) {
	index := bytes.LastIndex(text.Bytes(), substr)
	if index == -1 {
		return
	}
	if stripRemaining {
		text.Truncate(index)
		return
	}
	b := text.Bytes()
	copy(b[index:], b[index+len(substr):])
	text.Truncate(text.Len() - len(substr))
}

// insertBeforeLastWhitespace inserts text before trailing whitespace.
// If no trailing whitespace exists, appends to the end.
func insertBeforeLastWhitespace(s *bytes.Buffer, text string) {
	index := s.Len() - 1
	for index >= 0 && isWhitespace(rune(s.Bytes()[index])) {
		index--
	}
	midWriteString(s, index+1, text)
}

func isHex(c rune) bool {
	return (c >= codeZero && c <= codeNine) ||
		(c >= codeUppercaseA && c <= codeUppercaseF) ||
		(c >= codeLowercaseA && c <= codeLowercaseF)
}

func isDigit(c rune) bool {
	return c >= codeZero && c <= codeNine
}

// isValidStringCharacter checks if a character is valid inside a JSON string.
// Valid characters are >= U+0020 (space).
func isValidStringCharacter(c rune) bool {
	return c >= 0x0020
}

func isDelimiter(c rune) bool {
	return c == ',' || c == ':' || c == '[' || c == ']' || c == '/' ||
		c == '{' || c == '}' || c == '(' || c == ')' || c == '\n' || c == '+'
}

func isStartOfValue(c rune) bool {
	return c == '{' || c == '[' || c == '_' || c == '-' || isQuote(c) ||
		(c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func isControlCharacter(c rune) bool {
	return c == codeNewline ||
		c == codeReturn ||
		c == codeTab ||
		c == codeBackspace ||
		c == codeFormFeed
}

func isWhitespace(c rune) bool {
	return c == codeSpace ||
		c == codeNewline ||
		c == codeTab ||
		c == codeReturn
}

// isSpecialWhitespace checks if a rune is a special whitespace character.
func isSpecialWhitespace(c rune) bool {
	return c == codeNonBreakingSpace ||
		c == codeMongolianVowelSeparator ||
		(c >= codeEnQuad && c <= codeZeroWidthSpace) ||
		c == codeNarrowNoBreakSpace ||
		c == codeMediumMathematicalSpace ||
		c == codeIdeographicSpace ||
		c == codeZeroWidthNoBreakSpace
}

func isQuote(c rune) bool {
	return isDoubleQuoteLike(c) || isSingleQuoteLike(c)
}

// isDoubleQuoteLike checks if a rune is a double quote or variant.
func isDoubleQuoteLike(c rune) bool {
	return c == codeDoubleQuote ||
		c == codeDoubleQuoteLeft ||
		c == codeDoubleQuoteRight
}

func isDoubleQuote(c rune) bool {
	return c == codeDoubleQuote
}

// isSingleQuoteLike checks if a rune is a single quote or variant.
func isSingleQuoteLike(c rune) bool {
	return c == codeQuote ||
		c == codeQuoteLeft ||
		c == codeQuoteRight ||
		c == codeGraveAccent ||
		c == codeAcuteAccent
}

func isSingleQuote(c rune) bool {
	return c == codeQuote
}

func endQuoteMatcher(startQuote rune) func(rune) bool {
	switch {
	case isDoubleQuote(startQuote):
		return isDoubleQuote
	case isSingleQuote(startQuote):
		return isSingleQuote
	case isSingleQuoteLike(startQuote):
		return isSingleQuoteLike
	default:
		return isDoubleQuoteLike
	}
}

// endsWithCommaOrNewline checks if the string ends with a comma or newline.
// Only matches commas outside of quoted strings.
func endsWithCommaOrNewline(text string) bool {
	if len(text) == 0 {
		return false
	}

	runePointer := GetRunesFromString(text)
	defer PutRunes(runePointer)
	runes := *runePointer
	i := len(runes) - 1

	// Skip trailing whitespace (excluding newlines)
	for i >= 0 && (runes[i] == ' ' || runes[i] == '\t' || runes[i] == '\r') {
		i--
	}

	if i < 0 {
		return false
	}

	if runes[i] != ',' && runes[i] != '\n' {
		return false
	}

	// If text ends with a quote, use regex to verify comma is outside string
	trimmed := strings.TrimSpace(text)
	if len(trimmed) > 0 && trimmed[len(trimmed)-1] == '"' {
		return endsWithCommaOrNewlineRe.MatchString(text)
	}

	return true
}

func isFunctionNameCharStart(c rune) bool {
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || c == '_' || c == '$'
}

func isFunctionNameChar(c rune) bool {
	return isFunctionNameCharStart(c) || isDigit(c)
}

// isUnquotedStringDelimiter checks if a character is a delimiter for unquoted strings.
// Similar to isDelimiter but excludes ':' since colons are allowed inside
// unquoted values until a key/value separator is detected.
func isUnquotedStringDelimiter(c rune) bool {
	return c == ',' || c == '[' || c == ']' || c == '/' ||
		c == '{' || c == '}' || c == '\n' || c == '+'
}

func isWhitespaceExceptNewline(c rune) bool {
	return c == codeSpace || c == codeTab || c == codeReturn
}

// regexURLStart matches URL protocol prefixes.
var regexURLStart = regexp.MustCompile(`^(https?|ftp|mailto|file|data|irc)://`)

func isURLChar(c rune) bool {
	if (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') {
		return true
	}
	return c == '-' || c == '.' || c == '_' || c == '~' || c == ':' || c == '/' ||
		c == '?' || c == '#' || c == '@' || c == '!' || c == '$' || c == '&' ||
		c == '\'' || c == '(' || c == ')' || c == '*' || c == '+' || c == ';' ||
		c == '=' || c == '%'
}

// Pre-compiled regular expressions for improved performance.
// These are compiled once at package initialization time.
var (
	leadingZeroRe            = regexp.MustCompile(`^-?0\d`)
	endsWithCommaOrNewlineRe = regexp.MustCompile(`"[ \t\r]*[,\n][ \t\r]*$`)
	driveLetterRe            = regexp.MustCompile(`^[A-Za-z]:\\`)
	containsDriveRe          = regexp.MustCompile(`[A-Za-z]:\\`)
	base64Re                 = regexp.MustCompile(`^[A-Za-z0-9+/=]{20,}$`)
	fileExtensionRe          = regexp.MustCompile(`(?i)\.[a-z0-9]{2,5}(\?|$|\\|"|/)`)
	urlEncodingRe            = regexp.MustCompile(`%[0-9a-fA-F]{2}`)
)

// windowsPathPatterns contains common Windows directory patterns for path detection.
var windowsPathPatterns = [][]byte{
	// System directories
	[]byte("program files"), []byte("system32"), []byte("windows\\"), []byte("programdata"),
	// User directories
	[]byte("users\\"), []byte("documents"), []byte("desktop"), []byte("downloads"), []byte("music"), []byte("pictures"), []byte("videos"), []byte("appdata"), []byte("roaming"), []byte("public"),
	// System functional directories
	[]byte("temp\\"), []byte("fonts"), []byte("startup"), []byte("sendto"), []byte("recent"), []byte("nethood"), []byte("cookies"), []byte("cache"), []byte("history"), []byte("favorites"), []byte("templates"),
	// Web and development directories
	[]byte("inetpub"), []byte("wwwroot"), []byte("node_modules"), []byte("npm"),
}

// unixPathPatterns contains common Unix/macOS directory patterns for path detection.
var unixPathPatterns = [][]byte{
	// Standard Unix directories
	[]byte("/bin/"), []byte("/etc/"), []byte("/var/"), []byte("/usr/"), []byte("/opt/"), []byte("/home/"), []byte("/tmp/"), []byte("/lib/"), []byte("/lib64/"),
	// System directories
	[]byte("/proc/"), []byte("/dev/"), []byte("/sys/"), []byte("/run/"), []byte("/srv/"), []byte("/mnt/"), []byte("/media/"), []byte("/boot/"), []byte("/snap/"),
	// Application and data directories
	[]byte("/usr/share/"), []byte("/usr/local/"), []byte("/usr/src/"), []byte("/var/log/"), []byte("/var/lib/"), []byte("/var/cache/"), []byte("/var/spool/"),
	// macOS specific directories
	[]byte("/Applications/"), []byte("/Library/"), []byte("/System/"), []byte("/Users/"),
}

// commonFileExtensions contains file extensions commonly found in file paths.
var commonFileExtensions = [][]byte{
	// Configuration files
	[]byte(".config"), []byte(".cfg"), []byte(".ini"), []byte(".conf"), []byte(".properties"), []byte(".toml"),
	// Data formats
	[]byte(".json"), []byte(".xml"), []byte(".yml"), []byte(".yaml"), []byte(".csv"), []byte(".tsv"),
	// Backup and temporary files
	[]byte(".backup"), []byte(".bak"), []byte(".old"), []byte(".tmp"), []byte(".temp"), []byte(".swp"), []byte(".~"),
	// Log and debug files
	[]byte(".log"), []byte(".out"), []byte(".err"), []byte(".debug"), []byte(".trace"),
	// Database files
	[]byte(".db"), []byte(".sqlite"), []byte(".sqlite3"), []byte(".mdb"),
	// Document files
	[]byte(".txt"), []byte(".md"), []byte(".readme"), []byte(".doc"), []byte(".docx"), []byte(".pdf"),
	// Archive files
	[]byte(".zip"), []byte(".tar"), []byte(".gz"), []byte(".rar"), []byte(".7z"), []byte(".bz2"), []byte(".xz"),
	// Code files
	[]byte(".js"), []byte(".ts"), []byte(".py"), []byte(".go"), []byte(".java"), []byte(".cpp"), []byte(".c"), []byte(".h"), []byte(".cs"), []byte(".php"), []byte(".rb"), []byte(".rs"),
	// Media files
	[]byte(".mp3"), []byte(".mp4"), []byte(".jpg"), []byte(".jpeg"), []byte(".png"), []byte(".gif"), []byte(".bmp"), []byte(".webp"), []byte(".svg"), []byte(".ico"),
	// Data files
	[]byte(".dat"), []byte(".bin"), []byte(".raw"), []byte(".dump"),
}

func hasExcessiveEscapeSequences(content []byte) bool {
	if len(content) < 3 {
		return false
	}

	unicodeCount := 0
	const unicodeEscapeLen = 6
	for i := 0; i+unicodeEscapeLen <= len(content); {
		if content[i] == '\\' && content[i+1] == 'u' &&
			isHex(rune(content[i+2])) &&
			isHex(rune(content[i+3])) &&
			isHex(rune(content[i+4])) &&
			isHex(rune(content[i+5])) {
			unicodeCount++
			i += unicodeEscapeLen
			continue
		}
		i++
	}
	if unicodeCount >= 2 && float64(unicodeCount*unicodeEscapeLen)/float64(len(content)) > 0.6 {
		return true
	}

	escapeCount := 0
	for i := range len(content) - 1 {
		if content[i] == '\\' {
			next := content[i+1]
			if next == 'n' || next == 't' || next == 'r' || next == 'b' || next == 'f' || next == '"' || next == '\\' {
				escapeCount++
			}
		}
	}

	return escapeCount > 0 && float64(escapeCount*2)/float64(len(content)) > 0.3
}

func isLikelyTextBlob(content []byte, text []rune) bool {
	if len(content) < 3 {
		return false
	}

	// Multiple consecutive spaces (rare in paths)
	if bytes.Contains(content, []byte("  ")) {
		return true
	}

	// Contains line breaks or tabs
	if bytes.ContainsAny(content, "\n\t\r") {
		return true
	}

	// Sentence-like punctuation patterns
	if bytes.Contains(content, []byte(". ")) || bytes.Contains(content, []byte("! ")) || bytes.Contains(content, []byte("? ")) {
		return true
	}

	// Too many spaces for a typical path (more than 5 spaces instead of 3)
	spaceCount := bytes.Count(content, []byte(" "))
	if spaceCount > 5 {
		return true
	}

	// Sentence-like capitalization pattern (more restrictive)
	if len(text) > 10 && text[0] >= 'A' && text[0] <= 'Z' && spaceCount > 2 {
		lowercaseAfterSpace := 0
		foundSpace := false
		for _, r := range text[1:] {
			if r == ' ' {
				foundSpace = true
			} else if foundSpace && r >= 'a' && r <= 'z' {
				lowercaseAfterSpace++
			}
		}
		if lowercaseAfterSpace >= 3 {
			return true
		}
	}
	return false
}

func isBase64String(content []byte) bool {
	if len(content) < 20 {
		return false
	}
	return base64Re.Match(content)
}

func hasURLEncoding(content []byte) bool {
	return urlEncodingRe.Match(content)
}

func isWindowsAbsolutePath(content []byte) bool {
	return driveLetterRe.Match(content) || containsDriveRe.Match(content)
}

func isUNCPath(content []byte) bool {
	if !bytes.HasPrefix(content, []byte(`\\`)) || bytes.HasPrefix(content, []byte(`\\\\`)) {
		return false
	}

	partIndex := 0
	for part := range bytes.SplitSeq(content, []byte(`\`)) {
		switch partIndex {
		case 2:
			if len(part) == 0 {
				return false
			}
		case 3:
			return len(part) > 0
		}
		partIndex++
	}
	return false
}

func isUnixAbsolutePath(content []byte) bool {
	return bytes.HasPrefix(content, []byte("/")) || bytes.HasPrefix(content, []byte("~/"))
}

// is already lower cased
func cutProtocolPath(content, prefix []byte) ([]byte, bool) {
	if _, ok := bytes.CutPrefix(content, prefix); !ok {
		return nil, false
	}
	return content[len(prefix):], true
}

// is lower cased already
func isURLPath(content []byte) bool {
	if bytes.HasPrefix(content, []byte("http://")) || bytes.HasPrefix(content, []byte("https://")) {
		return false
	}

	for _, prefix := range [][]byte{[]byte("file://"), []byte("smb://")} {
		pathPart, ok := cutProtocolPath(content, prefix)
		if !ok {
			continue
		}

		return len(pathPart) > 1 && hasValidPathStructure(pathPart)
	}

	if ftpPath, ok := cutProtocolPath(content, []byte("ftp://")); ok {
		if slashIndex := bytes.Index(ftpPath, []byte("/")); slashIndex > 0 {
			return hasValidPathStructure(ftpPath[slashIndex:])
		}
	}

	return false
}

func countValidPathSegments(content, separator []byte) int {
	count := 0

	for part := range bytes.SplitSeq(content, separator) {
		part = bytes.TrimSpace(part)
		if len(part) > 0 && !bytes.Equal(part, []byte(".")) && !bytes.Equal(part, []byte("..")) {
			count++
		}
	}

	return count
}

func hasFileExtension(content []byte) bool {
	ext := filepath.Ext(string(content[max(0, len(content)-6):]))
	if len(ext) > 1 && len(ext) <= 6 {
		return true
	}

	return fileExtensionRe.Match(content)
}

// is lowercase already
func hasValidPathStructure(pathStr []byte) bool {
	if len(pathStr) < 2 {
		return false
	}

	separator := []byte("/")
	if bytes.Contains(pathStr, []byte("\\")) {
		separator = []byte("\\")
	} else if !bytes.Contains(pathStr, separator) {
		return false
	}

	meaningfulParts := countValidPathSegments(pathStr, separator)
	if meaningfulParts < 2 {
		return false
	}

	if hasFileExtension(pathStr) {
		return true
	}

	if meaningfulParts >= 3 {
		return true
	}

	value := matchesWindowsPathPattern(pathStr) ||
		bytes.HasPrefix(pathStr, []byte("/")) && matchesUnixPathPattern(pathStr)
	return value
}

func isValidPathCharacter(r rune) bool {
	if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
		return true
	}
	return r == '/' || r == '\\' || r == ':' || r == '.' ||
		r == '-' || r == '_' || r == ' ' || r == '~'
}

func hasReasonableCharacterDistribution(content []byte) bool {
	if len(content) == 0 {
		return false
	}

	validChars := 0
	for _, r := range bytes.Runes(content) {
		if isValidPathCharacter(r) {
			validChars++
		}
	}

	// At least 70% of characters should be valid path characters
	return float64(validChars)/float64(len(content)) >= 0.7
}

// is already lowercased
func matchesWindowsPathPattern(lowerContent []byte) bool {
	return slices.ContainsFunc(windowsPathPatterns, func(pattern []byte) bool {
		return bytes.Contains(lowerContent, pattern)
	})
}

// is already lowercased
func matchesUnixPathPattern(lowerContent []byte) bool {
	return slices.ContainsFunc(unixPathPatterns, func(pattern []byte) bool {
		return bytes.Contains(lowerContent, pattern)
	})
}

// is already lowercased
func hasCommonFileExtension(lowerContent []byte) bool {
	return slices.ContainsFunc(commonFileExtensions, func(ext []byte) bool {
		return bytes.HasSuffix(lowerContent, ext)
	})
}

// is already lowercase
func isExcludedURL(content []byte) bool {
	if bytes.HasPrefix(content, []byte("http://")) || bytes.HasPrefix(content, []byte("https://")) {
		return true
	}
	if ftpPath, ok := cutProtocolPath(content, []byte("ftp://")); ok {
		return !bytes.Contains(ftpPath, []byte("/"))
	}
	return false
}

func passesEarlyExclusionFilters(content []byte, text []rune) bool {
	return !hasExcessiveEscapeSequences(content) &&
		!isLikelyTextBlob(content, text) &&
		!isBase64String(content) &&
		!hasURLEncoding(content)
}

// is lower case already
func matchesAbsolutePathFormat(content []byte) bool {
	return isURLPath(content) ||
		isWindowsAbsolutePath(content) ||
		isUNCPath(content) ||
		isUnixAbsolutePath(content)
}

// content is already lower case
func isLikelyFilePath(content []byte, text []rune) bool {
	if len(content) < 2 {
		return false
	}

	if isExcludedURL(content) {
		return false
	}

	if !passesEarlyExclusionFilters(content, text) {
		return false
	}

	if matchesAbsolutePathFormat(content) {
		return true
	}

	hasForwardSlash := bytes.Contains(content, []byte("/"))
	hasBackslash := bytes.Contains(content, []byte("\\"))
	if !hasForwardSlash && !hasBackslash {
		return false
	}

	if matchesWindowsPathPattern(content) {
		return true
	}

	if hasForwardSlash && matchesUnixPathPattern(content) {
		return true
	}

	if hasFileExtension(content) && hasCommonFileExtension(content) {
		return true
	}

	if !hasReasonableCharacterDistribution(content) {
		return false
	}
	return hasValidPathStructure(content)
}

func analyzePotentialFilePath(text []rune, startPos int) bool {
	if startPos >= len(text) || !isQuote(text[startPos]) {
		return false
	}

	isEndQuote := endQuoteMatcher(text[startPos])
	i := startPos + 1
	lowerContentBuilder := GetBuffer()
	defer PutBuffer(lowerContentBuilder)
	hasPathSeparator := false

	const maxScanLength = 150
	for i < len(text) && i < startPos+maxScanLength {
		char := text[i]

		if isEndQuote(char) {
			break
		}

		if char == '\\' || char == '/' {
			hasPathSeparator = true
		}

		if char == '\\' && i+1 < len(text) {
			nextChar := text[i+1]
			switch nextChar {
			case '"', '\\', '/', 'b', 'f', 'n', 'r', 't':
				lowerContentBuilder.WriteByte('\\')
				lowerContentBuilder.WriteRune(nextChar) // don't need to ensure lowercase, these already are!
				i += 2
				continue
			case 'u':
				if i+5 < len(text) {
					for range 6 {
						lowerContentBuilder.WriteRune(text[i]) // this is an encoded value
						i++
					}
					continue
				}
			}
		}
		lowerContentBuilder.WriteRune(unicode.ToLower(char))
		i++
	}
	return hasPathSeparator && lowerContentBuilder.Len() >= 3 && isLikelyFilePath(lowerContentBuilder.Bytes(), text[startPos+1:])
}

// inserts values into the middle of the buffer at insertAt, keeping everything after it and everything before it
func midWriteString(buf *bytes.Buffer, insertAt int, values ...string) {
	if len(values) == 0 {
		return
	}
	origLen := buf.Len()
	valuesLen := 0
	// first write new values at the end, potentially expanding buffer and calculate added length
	for _, value := range values {
		valuesLen += len(value)
		buf.WriteString(value)
	}
	// have the total length correct now, so copy original values to their correct locations
	allocated := buf.Bytes()
	copy(allocated[insertAt+valuesLen:], allocated[insertAt:origLen])
	ptr := insertAt
	for _, value := range values {
		copy(allocated[ptr:], value)
		ptr += len(value)
	}
}

var bufferPool = sync.Pool{
	New: func() any {
		return new(bytes.Buffer)
	},
}

func GetBuffer() *bytes.Buffer {
	buf := bufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	return buf
}

func PutBuffer(buf *bytes.Buffer) {
	bufferPool.Put(buf)
}

var runePool = sync.Pool{
	New: func() any {
		return (*[]rune)(nil)
	},
}

func GetRunesFromString(source string) *[]rune {
	rp := runePool.Get().(*[]rune)
	if rp == nil || cap(*rp) < len(source) {
		rp = new(make([]rune, 0, len(source)))
	} else {
		*rp = (*rp)[:0]
	}
	for _, r := range source {
		*rp = append(*rp, r)
	}
	return rp
}

func GetRunesFromBuffer(source *bytes.Buffer) *[]rune {
	rp := runePool.Get().(*[]rune)
	if rp == nil || cap(*rp) < source.Len() {
		rp = new(make([]rune, 0, source.Len()))
	} else {
		*rp = (*rp)[:0]
	}
	b := source.Bytes()
	for len(b) > 0 {
		r, l := utf8.DecodeRune(b)
		*rp = append(*rp, r)
		b = b[l:]
	}
	return rp
}

func PutRunes(runes *[]rune) {
	if runes == nil {
		return
	}
	runePool.Put(runes)
}
