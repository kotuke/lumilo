package main

import (
	"testing"
	"time"

	"github.com/kotuke/syntha/internal/core"
)

func TestThermalAlerts(t *testing.T) {
	var s thermalAlerts
	start := time.Unix(1, 0)
	step := func(sec int, state thermalState, running bool, want thermalState, wait int) {
		t.Helper()
		alert, next := s.step(start.Add(time.Duration(sec)*time.Second), state, running)
		if alert != want || next != time.Duration(wait)*time.Second {
			t.Fatalf("at %ds: got alert %d, wait %s; want alert %d, wait %ds", sec, alert, next, want, wait)
		}
	}
	step(0, nominal, true, nominal, 0)
	step(1, fair, true, nominal, 0)
	step(2, serious, true, nominal, 30)
	step(31, serious, true, nominal, 1)
	step(32, serious, true, serious, 0)
	step(47, serious, true, nominal, 0)
	step(48, critical, true, critical, 0)
	step(49, critical, true, nominal, 0)
	step(50, serious, true, nominal, 0)
	step(51, fair, true, nominal, 0)
	step(350, critical, true, nominal, 0) // 4:59 cool, then hot again
	step(351, nominal, true, nominal, 0)
	step(570, fair, true, nominal, 0)
	step(651, critical, true, critical, 0)
}

func TestThermalInterrupted(t *testing.T) {
	var s thermalAlerts
	now := time.Now()
	s.step(now, serious, true)
	s.step(now.Add(20*time.Second), fair, true)
	s.step(now.Add(21*time.Second), serious, true)
	s.step(now.Add(30*time.Second), serious, false)
	if alert, wait := s.step(now.Add(time.Minute), critical, false); alert != nominal || wait != 0 {
		t.Fatal("warned while the engine was stopped")
	}
	if alert, wait := s.step(now.Add(2*time.Minute), serious, true); alert != nominal || wait != 30*time.Second {
		t.Fatal("counted time before the engine restarted")
	}
	if alert, wait := s.step(now.Add(121*time.Second), critical, true); alert != critical || wait != 0 {
		t.Fatal("critical must preempt the serious timer")
	}
	s.step(now.Add(122*time.Second), critical, false)
	if alert, _ := s.step(now.Add(123*time.Second), critical, true); alert != nominal {
		t.Fatal("engine restart repeated a warning without cooling down")
	}
}

func TestThermalRunning(t *testing.T) {
	for _, p := range []core.Phase{core.PhaseStopped, core.PhaseStopping, core.PhaseError, core.PhaseInstalling, core.PhaseNotInstalled} {
		if thermalRunning(p) {
			t.Errorf("phase %d treated as running", p)
		}
	}
	for _, p := range []core.Phase{core.PhaseLoading, core.PhaseReady, core.PhaseGenerating, core.PhaseExternal, core.PhaseRestoring} {
		if !thermalRunning(p) {
			t.Errorf("phase %d treated as stopped", p)
		}
	}
}
