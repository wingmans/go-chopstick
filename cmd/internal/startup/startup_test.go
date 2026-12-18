package startup

import "testing"

func TestLogLevel(t *testing.T) {
	unset(t, "CHOP_LOG_LEVEL")
	t.Setenv("LOGLEVEL", "warn")
	t.Setenv("LOG_LEVEL", "info")

	if got := (Environment{}).LogLevel(nil, false); got != "info" {
		t.Errorf("environment level = %q", got)
	}

	level := "error"
	if got := (Environment{}).LogLevel(&level, false); got != "error" {
		t.Errorf("explicit level = %q", got)
	}

	if got := (Environment{}).LogLevel(&level, true); got != "debug" {
		t.Errorf("verbose worker level = %q", got)
	}

	t.Setenv("LOG_LEVEL", "")

	if got := (Environment{}).LogLevel(nil, false); got != "warn" {
		t.Errorf("legacy level = %q", got)
	}
}
