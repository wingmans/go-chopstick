package startup

import "testing"

func TestLogLevel(t *testing.T) {
	unset(t, "CHOP_LOG_LEVEL")

	if got, err := (Environment{}).LogLevel(nil, false); err != nil || got != "info" {
		t.Errorf("default level = %q", got)
	}

	t.Setenv("CHOP_LOG_LEVEL", "warn")

	if got, err := (Environment{}).LogLevel(nil, false); err != nil || got != "warn" {
		t.Errorf("environment level = %q", got)
	}

	t.Setenv("CHOP_LOG_LEVEL", "oops")

	if _, err := (Environment{}).LogLevel(nil, false); err == nil {
		t.Fatal("invalid environment level accepted")
	}

	level := "error"
	if got, err := (Environment{}).LogLevel(&level, false); err != nil || got != "error" {
		t.Errorf("explicit level = %q", got)
	}

	if got, err := (Environment{}).LogLevel(&level, true); err != nil || got != "debug" {
		t.Errorf("verbose worker level = %q", got)
	}
}
