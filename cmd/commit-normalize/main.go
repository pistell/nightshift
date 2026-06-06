// Command commit-normalize standardizes git commit messages to the
// Conventional Commits format (type(scope): subject), wraps the body, and
// preserves git trailers.
//
// Usage:
//
//	commit-normalize [flags] [file]
//
// With no file (or "-") it reads from stdin. It powers the commit-msg hook
// (--write) and CI validation (--check).
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/marcus/nightshift/internal/commitmsg"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

type options struct {
	check bool
	write bool
	quiet bool
	diff  bool
	path  string
}

func run(argv []string, stdin io.Reader, stdout, stderr io.Writer) int {
	opts, err := parseArgs(argv, stderr)
	if err != nil {
		fmt.Fprintf(stderr, "commit-normalize: %v\n", err)
		return 2
	}
	if opts == nil {
		return 0 // -h/--help already printed usage
	}
	if opts.check && opts.write {
		fmt.Fprintln(stderr, "commit-normalize: --check and --write are mutually exclusive")
		return 2
	}

	fromStdin := opts.path == "" || opts.path == "-"
	raw, err := readInput(opts.path, fromStdin, stdin)
	if err != nil {
		fmt.Fprintf(stderr, "commit-normalize: %v\n", err)
		return 2
	}

	res := commitmsg.Normalize(raw, commitmsg.DefaultRules())

	switch {
	case opts.check:
		if !opts.quiet {
			printReport(stderr, res)
		}
		if res.OK() {
			return 0
		}
		return 1

	case opts.write:
		if fromStdin {
			fmt.Fprint(stdout, res.Normalized)
		} else if res.Changed() {
			if err := os.WriteFile(opts.path, []byte(res.Normalized), 0o644); err != nil {
				fmt.Fprintf(stderr, "commit-normalize: %v\n", err)
				return 2
			}
		}
		if !opts.quiet && res.Changed() {
			fmt.Fprintln(stderr, "commit-normalize: normalized commit message")
			printReport(stderr, res)
		}
		// Some violations cannot be auto-fixed (empty subject, unknown type).
		// Re-check the normalized message and fail so the hook blocks the commit
		// when issues remain; a message that was successfully fixed still passes.
		final := commitmsg.Normalize(res.Normalized, commitmsg.DefaultRules())
		if !final.OK() {
			if !opts.quiet {
				fmt.Fprintln(stderr, "commit-normalize: message still has unresolved issues:")
				printReport(stderr, final)
			}
			return 1
		}
		return 0

	default:
		fmt.Fprint(stdout, res.Normalized)
		if opts.diff {
			printDiff(stderr, res)
		}
		if !opts.quiet {
			printReport(stderr, res)
		}
		return 0
	}
}

// parseArgs is a tiny hand-rolled parser so flags may appear before or after
// the optional file argument. Returns nil options when help was printed.
func parseArgs(argv []string, stderr io.Writer) (*options, error) {
	opts := &options{}
	for _, arg := range argv {
		switch arg {
		case "-h", "--help", "help":
			usage(stderr)
			return nil, nil
		case "--check":
			opts.check = true
		case "--write":
			opts.write = true
		case "--quiet", "-q":
			opts.quiet = true
		case "--diff":
			opts.diff = true
		default:
			if strings.HasPrefix(arg, "-") && arg != "-" {
				return nil, fmt.Errorf("unknown flag %q", arg)
			}
			if opts.path != "" {
				return nil, fmt.Errorf("multiple file arguments (%q and %q)", opts.path, arg)
			}
			opts.path = arg
		}
	}
	return opts, nil
}

func readInput(path string, fromStdin bool, stdin io.Reader) (string, error) {
	if fromStdin {
		b, err := io.ReadAll(stdin)
		if err != nil {
			return "", fmt.Errorf("read stdin: %w", err)
		}
		return string(b), nil
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", path, err)
	}
	return string(b), nil
}

func printReport(w io.Writer, res commitmsg.Result) {
	if len(res.Issues) == 0 {
		fmt.Fprintln(w, "✓ commit message conforms to the standard format")
		return
	}
	for _, is := range res.Issues {
		marker := "•"
		if is.Severity == commitmsg.SeverityError {
			marker = "✗"
		}
		fmt.Fprintf(w, "  %s %s: %s\n", marker, is.Code, is.Message)
	}
}

func printDiff(w io.Writer, res commitmsg.Result) {
	if !res.Changed() {
		return
	}
	fmt.Fprintln(w, "--- original")
	for _, line := range strings.Split(strings.TrimRight(res.Original, "\n"), "\n") {
		fmt.Fprintf(w, "- %s\n", line)
	}
	fmt.Fprintln(w, "+++ normalized")
	for _, line := range strings.Split(strings.TrimRight(res.Normalized, "\n"), "\n") {
		fmt.Fprintf(w, "+ %s\n", line)
	}
}

func usage(w io.Writer) {
	fmt.Fprint(w, `commit-normalize — standardize commit messages (Conventional Commits)

Usage:
  commit-normalize [flags] [file]

If no file is given (or "-"), the message is read from stdin.

Flags:
  --check    Validate only; exit non-zero if the message is not compliant.
  --write    Rewrite the message in place (stdout when reading stdin).
  --diff     Print a before/after diff of the normalization.
  --quiet    Suppress the report.
  -h         Show this help.

Examples:
  commit-normalize --check .git/COMMIT_EDITMSG
  commit-normalize --write .git/COMMIT_EDITMSG
  git log -1 --format=%B | commit-normalize --check -
`)
}
