package panel

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestAppIconChoice(t *testing.T) {
	b := newBench(t, "ru")
	m := b.m
	b.show(sample(), time.Hour)
	b.click(m.Settings())
	b.want(m.AppIcon(), m.IconMoonlight(), m.IconLilac(), m.IconPhosphor())
	b.click(m.IconMoonlight())
	b.notCalled("SetPrefs")
	b.click(m.IconLilac())
	if got := b.lastPrefs().AppIcon; got != "lilac" {
		t.Fatalf("clicked Lilac Mist, stored %q", got)
	}
	b.tt.Key(0, ui.KeyRight)
	b.tt.Frame()
	if got := b.lastPrefs().AppIcon; got != "phosphor" {
		t.Fatalf("arrow after Lilac Mist stored %q", got)
	}
	b.click(m.Back())
	b.click(m.Settings())
	b.click(m.IconPhosphor())
	if len(b.rec.prefs) != 2 {
		t.Errorf("choosing the selected icon changed the preferences: %+v", b.rec.prefs)
	}
	b.click(m.IconMoonlight())
	if got := b.lastPrefs().AppIcon; got != "moonlight" {
		t.Errorf("reset to Moonlight stored %q", got)
	}
	b.none(m.RestartNote())
	b.notCalled("Restart")
}

func TestAppIconFailure(t *testing.T) {
	b := newBench(t, "ar")
	b.tt.SetDark(true)
	pr := defaultPrefs()
	pr.AppIcon, pr.AppIconFailed = "phosphor", true
	b.p.SetPrefs(pr)
	b.show(sample(), time.Hour)
	b.click(b.m.Settings())
	b.want(b.m.AppIconFailed())
	b.click(b.m.IconPhosphor())
	b.notCalled("SetPrefs")
	b.click(b.m.IconLilac())
	b.tt.Frame()
	b.none(b.m.AppIconFailed())
	if got := b.lastPrefs(); got.AppIcon != "lilac" || got.AppIconFailed {
		t.Errorf("next choice after a failure stored %+v", got)
	}
}
