package loghelper

import "testing"

func TestInitZapLoggerLevel(t *testing.T) {
	if err := InitZapLogger("info", "test"); err != nil {
		t.Errorf("info: %v", err)
	}
	// An environment name is not a level.
	if err := InitZapLogger("prod", "test"); err == nil {
		t.Error("prod: want an error")
	}
}
