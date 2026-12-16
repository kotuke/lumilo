package main

import (
	"errors"
	"github.com/kotuke/syntha/internal/engine"
	"github.com/kotuke/syntha/internal/settings"
	"path/filepath"
	"testing"
)

type blockedStore struct{ fakeSecrets }

func (*blockedStore) Get(string) ([]byte, error) { return nil, errors.New("access denied") }

func TestProfileKeyMigration(t *testing.T) {
	const old = "ru.kotuke.lumilo"
	for _, tc := range []struct {
		name, bundle, current, legacy, wantService, wantKey string
		native, blocked                                     bool
	}{
		{"existing", synthaID, "", "previous", old, "previous", false, false},
		{"dev", synthaID + ".dev", "", "dev", old + ".dev", "dev", false, false},
		{"new", synthaID, "", "", synthaID, "", false, false},
		{"conflict", synthaID, "current", "previous", synthaID, "current", false, false},
		{"deleted", synthaID, "", "previous", synthaID, "", true, false},
		{"denied", synthaID, "", "denied", old, "", false, true},
		{"new denied", synthaID, "denied", "previous", synthaID, "", false, true},
		{"other", "sandbox", "", "previous", "sandbox", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			open := func(id string) secretStore {
				v := tc.current
				if id != tc.bundle {
					if id != tc.wantService && !(tc.name == "new" && id == old) {
						t.Fatal("unexpected lookup", id)
					}
					v = tc.legacy
				}
				if v == "denied" {
					return &blockedStore{}
				}
				if v == "" {
					return &fakeSecrets{}
				}
				return &fakeSecrets{items: map[string]string{secretAccount: v}}
			}
			id, store, b, err := profileKey(tc.bundle, tc.native, open)
			if id != tc.wantService || string(b) != tc.wantKey {
				t.Fatal("wrong key or service")
			}
			a := &app{secrets: store, service: id}
			a.st.Access = engine.AccessNetwork
			generated := a.takeKeyLocked(b, err)
			if (a.keyState == keyUnreadable) != tc.blocked || generated != (tc.wantKey == "" && !tc.blocked) {
				t.Fatal("unexpected key replacement or access state")
			}
			if tc.wantKey != "" {
				if a.terminalConfig().Service != id {
					t.Fatal("agent service differs")
				}
				a.key = "rotated"
				a.keyStored = false
				a.storeKey()
				if v, e := store.Get(secretAccount); e != nil || string(v) != "rotated" {
					t.Fatal("rotation failed")
				}
			}
		})
	}
}

func TestLoginMigration(t *testing.T) {
	for _, on := range []bool{true, false} {
		p := filepath.Join(t.TempDir(), "settings.json")
		s := settings.Defaults("")
		s.LoginApplied = true
		s.OpenAtLogin = on
		s.ManualUpdates = true
		s.Port = 9000
		if !needsLoginRegistration(s, synthaID) {
			t.Fatal("legacy login marker skipped")
		}
		s.LoginBundle = synthaID
		s.NativeKeychain = true
		if err := settings.Save(p, s); err != nil {
			t.Fatal(err)
		}
		got, err := settings.Load(p, settings.Defaults(""))
		if err != nil || needsLoginRegistration(got, synthaID) || got.OpenAtLogin != on || !got.ManualUpdates || !got.NativeKeychain || got.Port != 9000 {
			t.Fatal("preferences or migration marker lost", err)
		}
	}
}
