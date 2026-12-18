package hellomobile

import "strconv"

// Battery is implemented by the native shell.
type Battery interface {
	// Level is the charge in percent, or -1 when unknown.
	Level() int
	Charging() bool
}

func describeBattery(b Battery) string {
	if b == nil {
		return "unavailable"
	}
	level := b.Level()
	if level < 0 {
		return "unknown"
	}
	text := strconv.Itoa(level) + "%"
	if b.Charging() {
		text += " (charging)"
	}
	return text
}
