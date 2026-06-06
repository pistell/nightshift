package commitmsg

import (
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// normalizeNewlines converts CRLF and CR to LF.
func normalizeNewlines(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\r", "\n")
}

// scissors is git's default cut line; everything from it onward is dropped.
const scissors = " ------------------------ >8 ------------------------"

// stripComments removes lines that start with the comment char and drops
// everything below a scissors line, matching git's message cleanup.
func stripComments(lines []string, commentChar byte) []string {
	out := make([]string, 0, len(lines))
	for _, line := range lines {
		if len(line) > 0 && line[0] == commentChar {
			if strings.Contains(line, scissors) {
				break
			}
			continue
		}
		out = append(out, line)
	}
	return out
}

// trimTrailingSpace strips trailing spaces and tabs from every line.
func trimTrailingSpace(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = strings.TrimRight(line, " \t")
	}
	return out
}

// trimBlankEdges removes leading and trailing blank lines.
func trimBlankEdges(lines []string) []string {
	start, end := 0, len(lines)
	for start < end && strings.TrimSpace(lines[start]) == "" {
		start++
	}
	for end > start && strings.TrimSpace(lines[end-1]) == "" {
		end--
	}
	return lines[start:end]
}

// collapseSpaces collapses internal runs of spaces and tabs into a single space.
func collapseSpaces(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// lowerFirst lowercases the first letter unless the first word looks like an
// acronym or identifier (API, GitHub, OAuth, I), which should keep their case.
func lowerFirst(s string) string {
	if s == "" {
		return s
	}
	first := firstWord(s)
	if isAcronymLike(first) {
		return s
	}
	r := []rune(s)
	r[0] = unicode.ToLower(r[0])
	return string(r)
}

// firstWord returns the leading whitespace-delimited token of s.
func firstWord(s string) string {
	if i := strings.IndexAny(s, " \t"); i >= 0 {
		return s[:i]
	}
	return s
}

// isAcronymLike reports whether word should retain its original casing: an
// all-caps acronym, an internally-capitalized identifier, or the pronoun "I".
func isAcronymLike(word string) bool {
	if word == "I" {
		return true
	}
	runes := []rune(word)
	if len(runes) < 2 {
		return false
	}
	upper := 0
	for i, r := range runes {
		if i > 0 && unicode.IsUpper(r) {
			// Internal capital (GitHub, OAuth) or all-caps (API).
			return true
		}
		if unicode.IsUpper(r) {
			upper++
		}
	}
	return upper == len(runes)
}

// truncateAtWord shortens s to at most limit bytes, preferring to cut at a word
// boundary, and trims trailing spaces and periods. The cut is clamped to a rune
// boundary so multibyte subjects never yield invalid UTF-8 (which would also
// break idempotency).
func truncateAtWord(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := s[:limit]
	// Drop trailing bytes of a rune the byte cut split in half (a complete rune
	// that happens to end at the boundary stays — the prefix is still valid).
	for len(cut) > 0 && !utf8.ValidString(cut) {
		cut = cut[:len(cut)-1]
	}
	if i := strings.LastIndexAny(cut, " \t"); i > 0 {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, ". \t")
}

// wrapText greedily word-wraps s at width. Words longer than width are placed
// on their own line rather than broken. The result is idempotent: re-wrapping
// already-wrapped text reproduces the same lines.
func wrapText(s string, width int) []string {
	words := strings.Fields(s)
	if len(words) == 0 {
		return nil
	}
	var lines []string
	var cur strings.Builder
	for _, w := range words {
		switch {
		case cur.Len() == 0:
			cur.WriteString(w)
		case cur.Len()+1+len(w) <= width:
			cur.WriteByte(' ')
			cur.WriteString(w)
		default:
			lines = append(lines, cur.String())
			cur.Reset()
			cur.WriteString(w)
		}
	}
	if cur.Len() > 0 {
		lines = append(lines, cur.String())
	}
	return lines
}

// startsWithIndent reports whether line begins with a space or tab.
func startsWithIndent(line string) bool {
	return len(line) > 0 && (line[0] == ' ' || line[0] == '\t')
}

// isListItem reports whether s (already trimmed) begins with a bullet or
// numbered list marker.
func isListItem(s string) bool {
	if len(s) >= 2 && (s[0] == '-' || s[0] == '*' || s[0] == '+') && (s[1] == ' ' || s[1] == '\t') {
		return true
	}
	// Numbered: "1. " or "1) ".
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i > 0 && i < len(s) && (s[i] == '.' || s[i] == ')') {
		if i+1 < len(s) && (s[i+1] == ' ' || s[i+1] == '\t') {
			return true
		}
	}
	return false
}

// itoa is a tiny helper to keep issue messages allocation-light.
func itoa(n int) string { return strconv.Itoa(n) }
