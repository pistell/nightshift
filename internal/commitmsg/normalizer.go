package commitmsg

import (
	"regexp"
	"strings"
)

// Severity classifies a normalization issue.
type Severity string

const (
	// SeverityError marks a rule violation that fails --check.
	SeverityError Severity = "error"
	// SeverityWarn marks an advisory issue that does not fail --check.
	SeverityWarn Severity = "warn"
)

// Issue describes a single deviation from the standard format. Each issue is
// recorded as the message is normalized.
type Issue struct {
	Severity Severity
	Code     string
	Message  string
}

// Result is the outcome of normalizing a commit message.
type Result struct {
	// Original is the input message after line-ending normalization.
	Original string
	// Normalized is the standardized message (ends with a single newline if
	// non-empty).
	Normalized string
	// Issues lists every deviation found and corrected (or flagged).
	Issues []Issue
}

// Changed reports whether normalization altered the message.
func (r Result) Changed() bool { return r.Normalized != r.Original }

// OK reports whether the message satisfies the rules (no error-level issues
// and no rewrite required). Used by --check.
func (r Result) OK() bool {
	if r.Changed() {
		return false
	}
	for _, is := range r.Issues {
		if is.Severity == SeverityError {
			return false
		}
	}
	return true
}

// headerRe matches a Conventional Commits header: type(scope)!: subject.
// Scope and the breaking-change "!" are optional.
var headerRe = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9_]*)(?:\(([^)]*)\))?(!)?:[ \t]*(.*)$`)

// trailerRe matches a git trailer line: "Token: value". Tokens allow letters,
// digits and hyphens (Co-authored-by, Signed-off-by, Nightshift-Task, ...).
var trailerRe = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9-]*)[ \t]*:[ \t]?(.*)$`)

// breakingRe matches the special "BREAKING CHANGE:" / "BREAKING-CHANGE:" footer.
var breakingRe = regexp.MustCompile(`^BREAKING[ -]CHANGE[ \t]*:`)

// knownTrailerTokens are tokens always treated as trailers, even when the
// footer is the only paragraph in the message.
var knownTrailerTokens = map[string]bool{
	"co-authored-by":  true,
	"signed-off-by":   true,
	"acked-by":        true,
	"reviewed-by":     true,
	"tested-by":       true,
	"reported-by":     true,
	"suggested-by":    true,
	"cc":              true,
	"refs":            true,
	"closes":          true,
	"fixes":           true,
	"resolves":        true,
	"see-also":        true,
	"nightshift-task": true,
	"nightshift-ref":  true,
	"change-id":       true,
}

// Normalize standardizes raw using the given rules and returns the result.
func Normalize(raw string, rules Rules) Result {
	original := normalizeNewlines(raw)
	res := Result{Original: original}

	lines := strings.Split(original, "\n")
	if rules.StripComments {
		lines = stripComments(lines, rules.CommentChar)
	}
	lines = trimTrailingSpace(lines)
	lines = trimBlankEdges(lines)

	if len(lines) == 0 {
		res.Issues = append(res.Issues, Issue{SeverityError, "empty", "commit message is empty"})
		return res
	}

	headerLine := lines[0]
	rest := lines[1:]

	body, trailers := splitTrailers(rest)
	body = trimBlankEdges(body)

	header := normalizeHeader(headerLine, rules, &res)
	body = normalizeBody(body, rules, &res)

	res.Normalized = render(header, body, trailers)
	if res.Normalized != original {
		// Surface a generic note only when no specific issue was recorded,
		// so --check still explains itself for whitespace-only fixes.
		if len(res.Issues) == 0 {
			res.Issues = append(res.Issues, Issue{SeverityWarn, "format", "reformatted to standard layout"})
		}
	}
	return res
}

// normalizeHeader parses and rewrites the header line, appending any issues.
func normalizeHeader(line string, rules Rules, res *Result) string {
	typ, scope, breaking, subject, ok := parseHeader(line, rules)
	if !ok {
		// Not a Conventional Commit header. Coerce by prepending the default
		// type and treating the whole line as the subject.
		res.Issues = append(res.Issues, Issue{
			SeverityError, "header-format",
			"header is not in Conventional Commits format (type(scope): subject); prefixed with '" + rules.DefaultType + "'",
		})
		typ, scope, breaking, subject = rules.DefaultType, "", false, strings.TrimSpace(line)
	} else {
		canonical, allowed := rules.canonicalType(typ)
		if canonical != typ {
			res.Issues = append(res.Issues, Issue{
				SeverityWarn, "type-normalized",
				"type '" + typ + "' normalized to '" + canonical + "'",
			})
		}
		if !allowed {
			res.Issues = append(res.Issues, Issue{
				SeverityError, "type-unknown",
				"unknown commit type '" + canonical + "'",
			})
		}
		typ = canonical
	}

	scope = normalizeScope(scope, res)
	subject = normalizeSubject(subject, rules, res)

	prefix := buildHeaderPrefix(typ, scope, breaking)
	// When the subject is empty, drop the prefix's trailing space so the header
	// never ends in whitespace (e.g. "feat:" not "feat: ").
	header := strings.TrimRight(prefix, " ")
	if subject != "" {
		header = prefix + subject
	}
	header = truncateHeader(header, prefix, subject, rules, res)
	return header
}

// parseHeader extracts the components of a header line. It first tries the
// strict Conventional Commits form, then a lenient "type subject" form when the
// first word is a recognized type.
func parseHeader(line string, rules Rules) (typ, scope string, breaking bool, subject string, ok bool) {
	if m := headerRe.FindStringSubmatch(line); m != nil {
		return m[1], m[2], m[3] == "!", m[4], true
	}
	// Lenient: "fix something" (missing colon) when first word is a type.
	fields := strings.Fields(line)
	if len(fields) >= 2 {
		if canonical, allowed := rules.canonicalType(fields[0]); allowed {
			return canonical, "", false, strings.TrimSpace(line[len(fields[0]):]), true
		}
	}
	return "", "", false, "", false
}

// buildHeaderPrefix assembles "type(scope)!: ".
func buildHeaderPrefix(typ, scope string, breaking bool) string {
	var b strings.Builder
	b.WriteString(typ)
	if scope != "" {
		b.WriteByte('(')
		b.WriteString(scope)
		b.WriteByte(')')
	}
	if breaking {
		b.WriteByte('!')
	}
	b.WriteString(": ")
	return b.String()
}

// normalizeScope trims and lowercases the scope.
func normalizeScope(scope string, res *Result) string {
	trimmed := strings.ToLower(strings.TrimSpace(scope))
	if trimmed != scope && scope != "" {
		res.Issues = append(res.Issues, Issue{SeverityWarn, "scope-normalized", "scope normalized to '" + trimmed + "'"})
	}
	return trimmed
}

// normalizeSubject trims whitespace, collapses internal runs of spaces, strips
// trailing periods, and applies the configured casing.
func normalizeSubject(subject string, rules Rules, res *Result) string {
	out := collapseSpaces(strings.TrimSpace(subject))

	if stripped := strings.TrimRight(out, ". \t"); stripped != out {
		res.Issues = append(res.Issues, Issue{SeverityWarn, "subject-trailing-period", "removed trailing period from subject"})
		out = stripped
	}

	if rules.SubjectCase == SubjectCaseLower {
		if lowered := lowerFirst(out); lowered != out {
			res.Issues = append(res.Issues, Issue{SeverityWarn, "subject-case", "lowercased subject's first letter"})
			out = lowered
		}
	}

	if out == "" {
		res.Issues = append(res.Issues, Issue{SeverityError, "subject-empty", "subject is empty"})
	}
	return out
}

// truncateHeader shortens the subject so the full header fits within the hard
// limit, and warns when it merely exceeds the soft limit.
func truncateHeader(header, prefix, subject string, rules Rules, res *Result) string {
	if len(header) <= rules.SubjectHardLimit {
		if len(header) > rules.SubjectSoftLimit {
			res.Issues = append(res.Issues, Issue{
				SeverityWarn, "subject-long",
				"header exceeds recommended " + itoa(rules.SubjectSoftLimit) + " columns",
			})
		}
		return header
	}

	avail := rules.SubjectHardLimit - len(prefix)
	if avail <= 0 {
		// Prefix alone overflows (huge scope); nothing safe to truncate.
		res.Issues = append(res.Issues, Issue{SeverityError, "header-long", "header prefix exceeds the hard limit"})
		return header
	}
	truncated := truncateAtWord(subject, avail)
	res.Issues = append(res.Issues, Issue{
		SeverityError, "subject-too-long",
		"header exceeds hard limit of " + itoa(rules.SubjectHardLimit) + " columns; subject truncated",
	})
	return prefix + truncated
}

// splitTrailers separates a trailing block of git trailers from the body by
// scanning upward from the end. The block is the contiguous run of trailer
// lines (and their continuations) at the bottom, bounded above by a blank line
// or body prose. To avoid swallowing prose, a run that is not separated from
// the body by a blank line (or that is the whole message) is only accepted when
// every token is a recognized trailer.
func splitTrailers(lines []string) (body, trailers []string) {
	lines = trimBlankEdges(lines)
	if len(lines) == 0 {
		return nil, nil
	}

	runStart := len(lines)
	for i := len(lines) - 1; i >= 0; i-- {
		if strings.TrimSpace(lines[i]) == "" {
			break // a blank line bounds the trailer block
		}
		if isContinuationLine(lines[i]) || isTrailerLine(lines[i]) {
			runStart = i
			continue
		}
		break
	}
	// Leading continuation lines belong to the body, not the trailer block.
	for runStart < len(lines) && isContinuationLine(lines[runStart]) {
		runStart++
	}

	run := lines[runStart:]
	if !containsTrailer(run) {
		return lines, nil
	}
	body = trimBlankEdges(lines[:runStart])

	separated := runStart > 0 && strings.TrimSpace(lines[runStart-1]) == ""
	if (len(body) == 0 || !separated) && !allKnownTrailers(run) {
		return lines, nil
	}
	return body, run
}

// isContinuationLine reports whether a line continues the previous trailer
// (indented with a space or tab).
func isContinuationLine(line string) bool {
	return strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
}

// isTrailerLine reports whether a line is a git trailer or BREAKING CHANGE footer.
func isTrailerLine(line string) bool {
	return breakingRe.MatchString(line) || trailerRe.MatchString(line)
}

// containsTrailer reports whether run has at least one non-continuation trailer.
func containsTrailer(run []string) bool {
	for _, line := range run {
		if isContinuationLine(line) {
			continue
		}
		if isTrailerLine(line) {
			return true
		}
	}
	return false
}

// allKnownTrailers reports whether every non-continuation line is a recognized
// trailer token (or BREAKING CHANGE).
func allKnownTrailers(run []string) bool {
	for _, line := range run {
		if isContinuationLine(line) {
			continue
		}
		if breakingRe.MatchString(line) {
			continue
		}
		m := trailerRe.FindStringSubmatch(line)
		if m == nil || !knownTrailerTokens[strings.ToLower(m[1])] {
			return false
		}
	}
	return true
}

// normalizeBody reflows body paragraphs to the wrap width while preserving
// blank lines, indented blocks, fenced code, and list items verbatim.
func normalizeBody(lines []string, rules Rules, res *Result) []string {
	if len(lines) == 0 {
		return nil
	}

	var out []string
	var para []string
	inFence := false
	wrapped := false

	flush := func() {
		if len(para) == 0 {
			return
		}
		joined := strings.Join(para, " ")
		w := wrapText(joined, rules.BodyWrapWidth)
		if len(w) != len(para) || strings.Join(w, "\n") != strings.Join(para, "\n") {
			wrapped = true
		}
		out = append(out, w...)
		para = nil
	}

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)

		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			flush()
			inFence = !inFence
			out = append(out, line)
			continue
		}
		if inFence {
			out = append(out, line)
			continue
		}
		if trimmed == "" {
			flush()
			// Collapse consecutive blanks into one separator.
			if len(out) > 0 && out[len(out)-1] != "" {
				out = append(out, "")
			}
			continue
		}
		// Indented lines and list items are preserved verbatim. A list item is
		// only a boundary at the start of a paragraph (buffer empty), which
		// keeps reflow idempotent.
		if startsWithIndent(line) || (len(para) == 0 && isListItem(trimmed)) {
			flush()
			out = append(out, line)
			continue
		}
		para = append(para, trimmed)
	}
	flush()

	out = trimBlankEdges(out)
	if wrapped {
		res.Issues = append(res.Issues, Issue{SeverityWarn, "body-wrapped", "wrapped body at " + itoa(rules.BodyWrapWidth) + " columns"})
	}
	return out
}

// render assembles the final message: header, a blank line, the body, a blank
// line, then the trailers. Sections are omitted when empty.
func render(header string, body, trailers []string) string {
	var b strings.Builder
	b.WriteString(header)
	if len(body) > 0 {
		b.WriteString("\n\n")
		b.WriteString(strings.Join(body, "\n"))
	}
	if len(trailers) > 0 {
		b.WriteString("\n\n")
		b.WriteString(strings.Join(trailers, "\n"))
	}
	b.WriteString("\n")
	return b.String()
}
