package spec

import (
	"regexp"
	"strings"
)

var (
	escapeCode = regexp.MustCompile("\x1b\\[[0-9;]*m")
	resultLine = regexp.MustCompile(`^checkmuxer: \S+ .+: (success|failure|cancelled|skipped|neutral|timed_out)( \(.*\))? in \S+$`)
)

// Plain is s without ANSI colour codes.
func Plain(s string) string { return escapeCode.ReplaceAllString(s, "") }

// IsResultLine says whether line, without colour, is the line checkmuxer
// prints on a check's result, as in "checkmuxer: ✅ lint: success in 1s".
func IsResultLine(line string) bool { return resultLine.MatchString(Plain(line)) }

// WithoutResultLines is s without the lines on checks' results.
func WithoutResultLines(s string) string {
	lines := strings.SplitAfter(s, "\n")
	kept := lines[:0]

	for _, l := range lines {
		if !IsResultLine(strings.TrimSuffix(l, "\n")) {
			kept = append(kept, l)
		}
	}

	return strings.Join(kept, "")
}
