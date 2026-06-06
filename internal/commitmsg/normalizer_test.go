package commitmsg

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNormalize(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "already normalized is unchanged",
			in:   "feat(agents): add model selection support\n",
			want: "feat(agents): add model selection support\n",
		},
		{
			name: "lowercase the type",
			in:   "Fix: correct the budget rounding\n",
			want: "fix: correct the budget rounding\n",
		},
		{
			name: "map type alias to canonical",
			in:   "feature(setup): add provider step\n",
			want: "feat(setup): add provider step\n",
		},
		{
			name: "strip trailing period from subject",
			in:   "docs: document the hook install.\n",
			want: "docs: document the hook install\n",
		},
		{
			name: "lowercase sentence-cased subject",
			in:   "fix: Correct the budget rounding\n",
			want: "fix: correct the budget rounding\n",
		},
		{
			name: "preserve acronym at subject start",
			in:   "feat: API client retries on 5xx\n",
			want: "feat: API client retries on 5xx\n",
		},
		{
			name: "preserve internally-capitalized word",
			in:   "docs: GitHub Actions workflow added\n",
			want: "docs: GitHub Actions workflow added\n",
		},
		{
			name: "lowercase and trim scope",
			in:   "fix( Budget ): off-by-one\n",
			want: "fix(budget): off-by-one\n",
		},
		{
			name: "coerce missing colon when first word is a type",
			in:   "fix budget rounding\n",
			want: "fix: budget rounding\n",
		},
		{
			name: "coerce non-conventional header with default type",
			in:   "Update the readme\n",
			want: "chore: update the readme\n",
		},
		{
			name: "preserve breaking-change marker",
			in:   "feat(api)!: drop the v1 endpoints\n",
			want: "feat(api)!: drop the v1 endpoints\n",
		},
		{
			name: "insert blank line between subject and body",
			in:   "fix: tighten budget math\nThe daily estimate could exceed allocation.\n",
			want: "fix: tighten budget math\n\nThe daily estimate could exceed allocation.\n",
		},
		{
			name: "collapse extra blank lines before body",
			in:   "fix: tighten budget math\n\n\n\nThe daily estimate could exceed allocation.\n",
			want: "fix: tighten budget math\n\nThe daily estimate could exceed allocation.\n",
		},
		{
			name: "wrap body at 72 columns",
			in: "feat: add scheduler\n\n" +
				"This is a fairly long paragraph that should be wrapped at seventy two columns because it clearly exceeds the configured body wrap width.\n",
			want: "feat: add scheduler\n\n" +
				"This is a fairly long paragraph that should be wrapped at seventy two\n" +
				"columns because it clearly exceeds the configured body wrap width.\n",
		},
		{
			name: "preserve trailers verbatim and separate with one blank line",
			in: "fix: tighten budget math\n\n" +
				"Body explaining the change.\n" +
				"Co-authored-by: Copilot <bot@users.noreply.github.com>\n" +
				"Nightshift-Task: commit-normalize\n",
			want: "fix: tighten budget math\n\n" +
				"Body explaining the change.\n\n" +
				"Co-authored-by: Copilot <bot@users.noreply.github.com>\n" +
				"Nightshift-Task: commit-normalize\n",
		},
		{
			name: "do not wrap trailers even when long",
			in: "chore: bump deps\n\n" +
				"Nightshift-Ref: https://github.com/marcus/nightshift/some/very/long/path/that/exceeds/seventy/two/columns\n",
			want: "chore: bump deps\n\n" +
				"Nightshift-Ref: https://github.com/marcus/nightshift/some/very/long/path/that/exceeds/seventy/two/columns\n",
		},
		{
			name: "strip comment lines",
			in: "feat: add report command\n" +
				"# Please enter the commit message for your changes.\n" +
				"# Lines starting with '#' will be ignored.\n",
			want: "feat: add report command\n",
		},
		{
			name: "preserve fenced code block verbatim",
			in: "docs: add example\n\n" +
				"Run it like so:\n\n" +
				"```\n" +
				"nightshift run --once --provider claude --model claude-opus-4-8 --verbose --extra\n" +
				"```\n",
			want: "docs: add example\n\n" +
				"Run it like so:\n\n" +
				"```\n" +
				"nightshift run --once --provider claude --model claude-opus-4-8 --verbose --extra\n" +
				"```\n",
		},
		{
			name: "preserve list items without wrapping",
			in: "chore: cleanup\n\n" +
				"- first item\n" +
				"- second item\n",
			want: "chore: cleanup\n\n" +
				"- first item\n" +
				"- second item\n",
		},
		{
			name: "normalize CRLF line endings",
			in:   "fix: windows newlines\r\n\r\nBody line one.\r\n",
			want: "fix: windows newlines\n\nBody line one.\n",
		},
		{
			name: "empty subject produces no trailing space",
			in:   "feat(scope):\n",
			want: "feat(scope):\n",
		},
		{
			name: "header with only whitespace subject is trimmed clean",
			in:   "fix:   \n",
			want: "fix:\n",
		},
	}

	rules := DefaultRules()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Normalize(tt.in, rules)
			if got.Normalized != tt.want {
				t.Fatalf("Normalize() mismatch\n--- got ---\n%q\n--- want ---\n%q", got.Normalized, tt.want)
			}
		})
	}
}

func TestNormalizeIdempotent(t *testing.T) {
	inputs := []string{
		"Fix: Correct the budget rounding.\n",
		"feature(setup): Add provider step\n\nThis is a fairly long paragraph that should be wrapped at seventy two columns because it clearly exceeds the width.\n\nNightshift-Task: commit-normalize\n",
		"Update the readme\n",
		"docs: add example\n\n```\nsome code that is very long and must not ever be wrapped at all even if very long\n```\n",
		"chore: cleanup\n\n- first item that is reasonably long but should remain a single list entry unwrapped\n- second item\n",
		"feat: " + strings.Repeat("世", 40) + "\n",
	}
	rules := DefaultRules()
	for i, in := range inputs {
		first := Normalize(in, rules).Normalized
		second := Normalize(first, rules).Normalized
		if first != second {
			t.Fatalf("input %d not idempotent\n--- first ---\n%q\n--- second ---\n%q", i, first, second)
		}
		// A normalized message must report OK on a second pass.
		if res := Normalize(first, rules); !res.OK() {
			t.Fatalf("input %d: normalized output is not OK: %+v", i, res.Issues)
		}
	}
}

func TestSubjectTruncation(t *testing.T) {
	rules := DefaultRules()
	long := "feat: " + strings.Repeat("a", 100) + "\n"
	res := Normalize(long, rules)
	header := strings.SplitN(res.Normalized, "\n", 2)[0]
	if len(header) > rules.SubjectHardLimit {
		t.Fatalf("header not truncated to hard limit: len=%d header=%q", len(header), header)
	}
	if !hasCode(res.Issues, "subject-too-long") {
		t.Fatalf("expected subject-too-long issue, got %+v", res.Issues)
	}
}

func TestTruncationRuneSafe(t *testing.T) {
	rules := DefaultRules()
	in := "feat: " + strings.Repeat("世", 40) + "\n"
	res := Normalize(in, rules)
	if !utf8.ValidString(res.Normalized) {
		t.Fatalf("normalized output is not valid UTF-8: %q", res.Normalized)
	}
	header := strings.SplitN(res.Normalized, "\n", 2)[0]
	if len(header) > rules.SubjectHardLimit {
		t.Fatalf("header exceeds hard limit: len=%d", len(header))
	}
	if second := Normalize(res.Normalized, rules).Normalized; second != res.Normalized {
		t.Fatalf("multibyte truncation not idempotent:\n%q\n%q", res.Normalized, second)
	}
}

func TestTruncationPrefersWordBoundary(t *testing.T) {
	rules := DefaultRules()
	in := "feat: add a new scheduler subsystem that coordinates many overnight agent runs nicely\n"
	res := Normalize(in, rules)
	header := strings.SplitN(res.Normalized, "\n", 2)[0]
	if len(header) > rules.SubjectHardLimit {
		t.Fatalf("header too long: %d", len(header))
	}
	if strings.HasSuffix(header, "-") || strings.HasSuffix(header, " ") {
		t.Fatalf("header should not end mid-word/space: %q", header)
	}
}

func TestCheckModeFlagsViolations(t *testing.T) {
	rules := DefaultRules()
	tests := []struct {
		name   string
		in     string
		wantOK bool
	}{
		{"compliant", "feat(agents): add model selection support\n", true},
		{"uppercase type", "Feat: add model selection\n", false},
		{"trailing period", "fix: correct rounding.\n", false},
		{"missing blank line", "fix: x\nbody\n", false},
		{"non-conventional", "update the readme\n", false},
		{"unknown type", "wibble: do a thing\n", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Normalize(tt.in, rules).OK(); got != tt.wantOK {
				t.Fatalf("OK()=%v want %v", got, tt.wantOK)
			}
		})
	}
}

func TestUnknownTypeRecorded(t *testing.T) {
	res := Normalize("wibble: do a thing\n", DefaultRules())
	if !hasCode(res.Issues, "type-unknown") {
		t.Fatalf("expected type-unknown issue, got %+v", res.Issues)
	}
}

func TestEmptyMessage(t *testing.T) {
	res := Normalize("\n\n#comment\n", DefaultRules())
	if res.OK() {
		t.Fatalf("empty message should not be OK")
	}
	if !hasCode(res.Issues, "empty") {
		t.Fatalf("expected empty issue, got %+v", res.Issues)
	}
}

func TestTrailerOnlyMessageWithUnknownTokenStaysBody(t *testing.T) {
	// A single-paragraph footer with a non-trailer token must stay in the body
	// rather than being swallowed as a trailer.
	res := Normalize("docs: note\n\nNote: this is just prose, not a trailer\n", DefaultRules())
	if !strings.Contains(res.Normalized, "Note: this is just prose") {
		t.Fatalf("prose line was lost: %q", res.Normalized)
	}
}

func hasCode(issues []Issue, code string) bool {
	for _, is := range issues {
		if is.Code == code {
			return true
		}
	}
	return false
}
