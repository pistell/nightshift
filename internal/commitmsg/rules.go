// Package commitmsg normalizes git commit messages to the Conventional
// Commits format (type(scope): subject), wrapping the body and preserving
// git trailers. It is used by the commit-normalize CLI and commit-msg hook.
package commitmsg

import "strings"

// SubjectCase controls how the subject line's first letter is cased.
type SubjectCase int

const (
	// SubjectCaseLower lowercases the first letter unless the first word
	// looks like an acronym or identifier (e.g. API, GitHub, OAuth).
	SubjectCaseLower SubjectCase = iota
	// SubjectCasePreserve leaves the subject's casing untouched.
	SubjectCasePreserve
)

// Rules configures commit message normalization. Use DefaultRules and adjust
// individual fields; every field has a sensible zero-free default.
type Rules struct {
	// Types is the set of allowed Conventional Commit types.
	Types []string
	// Aliases maps common type variants to a canonical type (feature->feat).
	// Keys must be lowercase.
	Aliases map[string]string
	// DefaultType is prepended when a header cannot be parsed as a
	// Conventional Commit in --write mode (e.g. chore).
	DefaultType string

	// SubjectSoftLimit is the recommended max header length; exceeding it
	// is a warning only (no rewrite). Conventionally 50.
	SubjectSoftLimit int
	// SubjectHardLimit is the max header length; the subject is truncated to
	// fit in --write mode. Conventionally 72.
	SubjectHardLimit int
	// BodyWrapWidth is the column at which body paragraphs are wrapped.
	BodyWrapWidth int

	// SubjectCase controls subject capitalization.
	SubjectCase SubjectCase

	// StripComments drops lines beginning with CommentChar (and everything
	// below a scissors line), matching git's commit message cleanup.
	StripComments bool
	// CommentChar is the comment marker git uses (default '#').
	CommentChar byte
}

// DefaultRules returns the standard nightshift commit message rules.
func DefaultRules() Rules {
	return Rules{
		Types: []string{
			"feat", "fix", "docs", "style", "refactor",
			"perf", "test", "build", "ci", "chore", "revert",
		},
		Aliases: map[string]string{
			"feature":       "feat",
			"features":      "feat",
			"bug":           "fix",
			"bugfix":        "fix",
			"hotfix":        "fix",
			"fixes":         "fix",
			"doc":           "docs",
			"documentation": "docs",
			"styles":        "style",
			"formatting":    "style",
			"refac":         "refactor",
			"refactoring":   "refactor",
			"performance":   "perf",
			"tests":         "test",
			"testing":       "test",
			"chores":        "chore",
			"builds":        "build",
			"reverts":       "revert",
		},
		DefaultType:      "chore",
		SubjectSoftLimit: 50,
		SubjectHardLimit: 72,
		BodyWrapWidth:    72,
		SubjectCase:      SubjectCaseLower,
		StripComments:    true,
		CommentChar:      '#',
	}
}

// canonicalType lowercases t, resolves aliases, and reports whether the result
// is an allowed type.
func (r Rules) canonicalType(t string) (canonical string, allowed bool) {
	canonical = strings.ToLower(strings.TrimSpace(t))
	if mapped, ok := r.Aliases[canonical]; ok {
		canonical = mapped
	}
	for _, allowedType := range r.Types {
		if canonical == allowedType {
			return canonical, true
		}
	}
	return canonical, false
}
