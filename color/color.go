// Package color improves information value of the output by adding colors.
package color

import (
	"os"
)

// Colors can upset the tabwriter alignment so use after tab.
const (
	green  = "\x1b[32m"
	yellow = "\x1b[33m"
	red    = "\x1b[31m"
	reset  = "\x1b[0m"
)

func Green(s string) string {
	if !use() {
		return s
	}
	return green + s + reset
}
func Yellow(s string) string {
	if !use() {
		return s
	}
	return yellow + s + reset
}
func Red(s string) string {
	if !use() {
		return s
	}
	return red + s + reset
}

// use reports whether stdout is a terminal that wants color. See https://no-color.org.
func use() bool {
	if os.Getenv("NO_COLOR") != "" || os.Getenv("TERM") == "dumb" {
		return false
	}
	fi, err := os.Stdout.Stat()
	return err == nil && fi.Mode()&os.ModeCharDevice != 0
}
