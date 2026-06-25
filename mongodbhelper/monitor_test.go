package mongodbhelper

import (
	"testing"
)

func TestNewCommandMonitor_Off(t *testing.T) {
	if got := newCommandMonitor(CommandMonitorOff); got != nil {
		t.Errorf("expected nil for off, got %v", got)
	}
}

func TestNewCommandMonitor_UnknownLevel(t *testing.T) {
	if got := newCommandMonitor("unknown"); got != nil {
		t.Errorf("expected nil for unknown level, got %v", got)
	}
}

func TestNewCommandMonitor_Error(t *testing.T) {
	m := newCommandMonitor(CommandMonitorError)
	if m == nil {
		t.Fatal("expected non-nil monitor for error level")
	}
	if m.Failed == nil {
		t.Error("expected Failed callback to be set")
	}
	if m.Started != nil {
		t.Error("expected Started callback to be nil")
	}
	if m.Succeeded != nil {
		t.Error("expected Succeeded callback to be nil")
	}
}

func TestNewCommandMonitor_All(t *testing.T) {
	m := newCommandMonitor(CommandMonitorAll)
	if m == nil {
		t.Fatal("expected non-nil monitor for all level")
	}
	if m.Started == nil {
		t.Error("expected Started callback to be set")
	}
	if m.Succeeded == nil {
		t.Error("expected Succeeded callback to be set")
	}
	if m.Failed == nil {
		t.Error("expected Failed callback to be set")
	}
}

func TestDefaultOptions_NoMonitor(t *testing.T) {
	o := defaultOptions()
	if o.commandMonitorLogLevel != CommandMonitorOff {
		t.Errorf("expected default level to be off, got %q", o.commandMonitorLogLevel)
	}
	if m := newCommandMonitor(o.commandMonitorLogLevel); m != nil {
		t.Errorf("expected no monitor attached by default, got %v", m)
	}
}
