// Package main implements provider-calibration, a standalone CLI tool that
// compares historical token usage between AI coding providers (Codex and
// Claude Code) to help calibrate nightshift's token budgets.
//
// It reads Codex session logs and Claude project logs, computes per-session
// usage metrics and summary statistics (mean, median, and percentiles), and
// reports the Codex/Claude token ratios used to suggest a budget multiplier.
// Output is rendered as a human-readable report or, with -json, as JSON.
package main
