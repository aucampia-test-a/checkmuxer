// Package colour decides whether a stream gets ANSI colour, and paints text
// for it by role.
package colour

import (
	"io"
	"os"

	"golang.org/x/term"
)

// The --color choices.
const (
	Auto   = "auto"
	Always = "always"
	Never  = "never"
)

// Enabled decides whether w gets colour: an explicit --color always or
// never wins, then NO_COLOR, then FORCE_COLOR, then w being a terminal, or
// GitHub Actions, whose job log renders colour.
func Enabled(choice string, w io.Writer, lookup func(string) (string, bool)) bool {
	switch choice {
	case Always:
		return true
	case Never:
		return false
	}

	if v, _ := lookup("NO_COLOR"); v != "" {
		return false
	}

	if v, _ := lookup("FORCE_COLOR"); v != "" && v != "0" {
		return true
	}

	if v, _ := lookup("GITHUB_ACTIONS"); v == "true" {
		return true
	}

	f, ok := w.(*os.File)

	return ok && term.IsTerminal(int(f.Fd()))
}

// Painter paints text by role, or leaves it as it is when colour is off.
// The zero Painter is off.
type Painter struct {
	on bool
}

// New is a Painter that paints when on.
func New(on bool) Painter { return Painter{on: on} }

// On says whether p paints.
func (p Painter) On() bool { return p.on }

// Error is for errors and failures.
func (p Painter) Error(s string) string { return p.paint("31", s) }

// Warning is for warnings.
func (p Painter) Warning(s string) string { return p.paint("33", s) }

// Pending is for what is still in progress.
func (p Painter) Pending(s string) string { return p.paint("33", s) }

// Success is for what succeeded.
func (p Painter) Success(s string) string { return p.paint("32", s) }

// Notice is for notices, names, paths and URLs.
func (p Painter) Notice(s string) string { return p.paint("36", s) }

// Dim is for what is cancelled, skipped or secondary.
func (p Painter) Dim(s string) string { return p.paint("2", s) }

// Bold is for what stands out.
func (p Painter) Bold(s string) string { return p.paint("1", s) }

// Conclusion paints s in the colour of a check run's conclusion or status.
func (p Painter) Conclusion(conclusion, s string) string {
	switch conclusion {
	case "success":
		return p.Success(s)
	case "failure", "timed_out", "action_required":
		return p.Error(s)
	case "", "queued", "in_progress":
		return p.Pending(s)
	default:
		return p.Dim(s)
	}
}

// Status paints s in the colour of an HTTP status's class.
func (p Painter) Status(status int, s string) string {
	switch {
	case status >= 500:
		return p.Error(s)
	case status >= 400:
		return p.Warning(s)
	case status >= 200 && status < 300:
		return p.Success(s)
	default:
		return s
	}
}

func (p Painter) paint(code, s string) string {
	if !p.on || s == "" {
		return s
	}

	return "\x1b[" + code + "m" + s + "\x1b[0m"
}
