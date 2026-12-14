// Package logger prints golem's coloured command line output.
package logger

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/fatih/color"
)

// A message prints when the logger's level is at least the message's. Fatal always prints.
const (
	levelError  = 2
	levelNotice = 3
	levelInfo   = 4
	levelDebug  = 5
	levelTrace  = 7
)

type CLILogger struct {
	level int
	width int
	out   io.Writer
	mu    sync.Mutex
}

// NewCLILogger returns a logger whose names are padded to width.
func NewCLILogger(level, width int) *CLILogger {
	return &CLILogger{level: level, width: width, out: os.Stdout}
}

type Line struct {
	log    *CLILogger
	name   string
	colour func(string, ...any) string
	show   bool
	fatal  bool
}

func (l *CLILogger) line(level int, name string, colour func(string, ...any) string) Line {
	return Line{log: l, name: name, colour: colour, show: l.level >= level}
}

func (l *CLILogger) Trace(name string) Line     { return l.line(levelTrace, name, Magenta) }
func (l *CLILogger) Debug(name string) Line     { return l.line(levelDebug, name, Blue) }
func (l *CLILogger) Info(name string) Line      { return l.line(levelInfo, name, Cyan) }
func (l *CLILogger) Success(name string) Line   { return l.line(levelNotice, name, Green) }
func (l *CLILogger) Highlight(name string) Line { return l.line(levelNotice, name, Yellow) }
func (l *CLILogger) Announce(name string) Line  { return l.line(levelNotice, name, MagentaBold) }
func (l *CLILogger) Error(name string) Line     { return l.line(levelError, name, Red) }

// Fatal prints and then exits with status 1.
func (l *CLILogger) Fatal(name string) Line {
	return Line{log: l, name: name, colour: RedBold, show: true, fatal: true}
}

func (ln Line) Msgf(format string, args ...any) {
	if ln.show {
		ln.log.mu.Lock()
		name := fmt.Sprintf("%-*s", ln.log.width, ln.name)
		fmt.Fprintf(ln.log.out, "%s | %s\n", ln.colour(name), fmt.Sprintf(format, args...))
		ln.log.mu.Unlock()
	}
	if ln.fatal {
		os.Exit(1)
	}
}

// Colour is left out when stdout is not a terminal (or NO_COLOR is set). With no arguments the text
// is printed as it is, so a "%" in it is safe.
func paint(format string, args []any, attributes ...color.Attribute) string {
	if len(args) > 0 {
		format = fmt.Sprintf(format, args...)
	}
	return color.New(attributes...).Sprint(format)
}

func Red(f string, a ...any) string         { return paint(f, a, color.FgRed) }
func Green(f string, a ...any) string       { return paint(f, a, color.FgGreen) }
func Yellow(f string, a ...any) string      { return paint(f, a, color.FgYellow) }
func Blue(f string, a ...any) string        { return paint(f, a, color.FgBlue) }
func Magenta(f string, a ...any) string     { return paint(f, a, color.FgMagenta) }
func Cyan(f string, a ...any) string        { return paint(f, a, color.FgCyan) }
func RedBold(f string, a ...any) string     { return paint(f, a, color.FgRed, color.Bold) }
func GreenBold(f string, a ...any) string   { return paint(f, a, color.FgGreen, color.Bold) }
func YellowBold(f string, a ...any) string  { return paint(f, a, color.FgYellow, color.Bold) }
func MagentaBold(f string, a ...any) string { return paint(f, a, color.FgMagenta, color.Bold) }
func CyanBold(f string, a ...any) string    { return paint(f, a, color.FgCyan, color.Bold) }
