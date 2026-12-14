package cli

import (
	"fmt"
	"time"

	"github.com/aucampia/checkmuxer/internal/colour"
	"github.com/aucampia/checkmuxer/internal/findings"
)

// printResult prints the line on a check's result to stderr, as in
// "checkmuxer: ✅ lint: success in 1.2s", with detail, such as the exit
// code, after the conclusion.
func printResult(env *Env, name, conclusion, detail string, d time.Duration) {
	p := env.Err
	result := conclusion
	if detail != "" {
		result += " (" + detail + ")"
	}

	fmt.Fprintf(env.Stderr, "%s %s %s: %s %s\n",
		p.Dim("checkmuxer:"), conclusionMark(conclusion), p.Bold(name), p.Conclusion(conclusion, result),
		p.Dim("in "+roundDuration(d.Seconds())))
}

// exitDetail is the exit code a failed check ended with, for printResult.
func exitDetail(conclusion string, exitCode int) string {
	if conclusion == "success" {
		return ""
	}

	return fmt.Sprintf("exit code %d", exitCode)
}

// findingsStyle colours findings by level: failures red, warnings yellow,
// notices dim, and their locations in cyan.
func findingsStyle(p colour.Painter) findings.Style {
	return findings.Style{
		Level: func(level, s string) string {
			switch level {
			case findings.Failure:
				return p.Error(s)
			case findings.Warning:
				return p.Warning(s)
			default:
				return p.Dim(s)
			}
		},
		Location: p.Notice,
	}
}
