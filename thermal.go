package main

import (
	"errors"
	"log"
	"time"

	"github.com/egoist/mygo"

	"github.com/kotuke/syntha/internal/core"
	"github.com/kotuke/syntha/locales"
)

// thermalState matches NSProcessInfoThermalState.
type thermalState int

const (
	nominal thermalState = iota
	fair
	serious
	critical
)

type thermalAlerts struct {
	seriousSince time.Time
	coolSince    time.Time
	warned       thermalState
}

// step returns the warning to show (nominal for none) and the time until a
// recheck, if needed. Keep the warning history across server restarts: only
// five uninterrupted minutes at nominal or fair begin a new episode.
func (s *thermalAlerts) step(now time.Time, state thermalState, running bool) (thermalState, time.Duration) {
	if !s.coolSince.IsZero() && now.Sub(s.coolSince) >= 5*time.Minute {
		s.warned = nominal
	}
	if state == nominal || state == fair {
		if s.coolSince.IsZero() {
			s.coolSince = now
		}
	} else {
		s.coolSince = time.Time{}
	}
	if !running || state != serious {
		s.seriousSince = time.Time{}
	}
	if !running || state <= s.warned {
		return nominal, 0
	}
	switch state {
	case serious:
		if s.seriousSince.IsZero() {
			s.seriousSince = now
		}
		if wait := 30*time.Second - now.Sub(s.seriousSince); wait > 0 {
			return nominal, wait
		}
	case critical:
		// Escalate immediately even if the serious warning has been shown.
	default:
		return nominal, 0
	}
	s.warned = state
	return state, 0
}

// Main thread only. A new watch for each opt-in distinguishes late permission
// replies, timer callbacks and delivery failures from those of the next watch.
type thermalMonitor struct{ watch *thermalWatch }

type thermalWatch struct {
	alerts  thermalAlerts
	running bool
	stop    func()
	timer   *time.Timer
}

func (m *thermalMonitor) close() {
	if w := m.watch; w != nil {
		m.watch = nil
		if w.timer != nil {
			w.timer.Stop()
		}
		if w.stop != nil {
			w.stop()
		}
	}
}

func thermalRunning(p core.Phase) bool {
	return p.Served() || p == core.PhaseLoading || p == core.PhaseUnresponsive
}

func (a *app) syncThermal(enabled bool) {
	if !enabled || a.quitting.Load() {
		a.thermal.close()
		return
	}
	running := thermalRunning(a.view.Phase)
	if w := a.thermal.watch; w != nil {
		if w.running != running {
			w.running = running
			w.check(a)
		}
		return
	}
	w := &thermalWatch{running: running}
	a.thermal.watch = w
	requestThermalPermission(func(granted bool) {
		a.win.Update(func() {
			if a.thermal.watch != w || a.quitting.Load() {
				return
			}
			if !granted {
				w.denied(a)
				return
			}
			w.stop = observeThermal(func() { w.check(a) })
			w.check(a)
		})
	})
}

func (w *thermalWatch) denied(a *app) {
	if a.thermal.watch == w && !a.quitting.Load() {
		a.thermal.close()
		a.thermalDenied()
	}
}

func (w *thermalWatch) check(a *app) {
	if a.thermal.watch != w || a.quitting.Load() || w.stop == nil {
		return
	}
	if w.timer != nil {
		w.timer.Stop()
		w.timer = nil
	}
	alert, wait := w.alerts.step(time.Now(), macThermalState(), w.running)
	if wait > 0 {
		w.timer = time.AfterFunc(wait, func() {
			a.win.Update(func() { w.check(a) })
		})
	}
	opts := mygo.NotificationOptions{ID: "syntha.thermal"}
	switch alert {
	case serious:
		opts.Title, opts.Body = locales.ThermalSeriousTitle(), locales.ThermalSeriousBody()
	case critical:
		opts.Title, opts.Body = locales.ThermalCriticalTitle(), locales.ThermalCriticalBody()
	default:
		return
	}
	// Show waits for the system. Keep the main loop free while it does.
	go func() {
		err := mygo.NewNotification(opts).Show()
		if errors.Is(err, mygo.ErrNotificationsDenied) {
			a.win.Update(func() { w.denied(a) })
		} else if err != nil {
			log.Println("thermal notification:", err)
		}
	}()
}
