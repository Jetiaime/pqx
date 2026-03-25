package render

import (
	"fmt"
	"os"
)

var disableColor bool

func SetNoColor(disabled bool) {
	disableColor = disabled
}

func useColor() bool {
	if disableColor {
		return false
	}
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	info, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func colorize(code string, s string) string {
	if !useColor() {
		return s
	}
	return fmt.Sprintf("\x1b[%sm%s\x1b[0m", code, s)
}

func Cyan(s string) string { return colorize("36", s) }

func Yellow(s string) string { return colorize("33", s) }

func Blue(s string) string { return colorize("34", s) }

func Magenta(s string) string { return colorize("35", s) }

func Green(s string) string { return colorize("32", s) }

func DarkGray(s string) string { return colorize("90", s) }
