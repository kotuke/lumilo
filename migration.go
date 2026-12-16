package main

import (
	"errors"

	"github.com/egoist/mygo"
	"github.com/kotuke/syntha/internal/settings"
)

const synthaID = "ru.kotuke.syntha"

// Keep an existing key in one place. Both the server and agents must use
// the same service, including after rotation, deletion or a rollback.
// Only a definite miss permits probing the previous service.
func profileKey(bundle string, native bool, open func(string) secretStore) (string, secretStore, []byte, error) {
	store := open(bundle)
	key, err := store.Get(secretAccount)
	if !native && errors.Is(err, mygo.ErrSecretNotFound) && (bundle == synthaID || bundle == synthaID+".dev") {
		oldID := "ru.kotuke.lumilo" + bundle[len(synthaID):]
		old := open(oldID)
		value, oldErr := old.Get(secretAccount)
		if !errors.Is(oldErr, mygo.ErrSecretNotFound) {
			return oldID, old, value, oldErr
		}
	}
	return bundle, store, key, err
}

func needsLoginRegistration(st settings.Settings, bundle string) bool {
	return !st.LoginApplied || (bundle == synthaID && st.LoginBundle != bundle)
}
