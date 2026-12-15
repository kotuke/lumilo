// Syntha is a macOS menu-bar panel for local LLM engines.
package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"

	"github.com/kotuke/syntha/internal/appdata"
)

func main() {
	// MyGo includes the app name in the lock key. Keep both versions
	// from running servers or writing the same profile concurrently.
	name := mygo.App.Name()
	mygo.App.SetName(appdata.LegacyName(name))
	locked := mygo.App.RequestSingleInstanceLock()
	mygo.App.SetName(name)
	if !locked {
		return
	}
	if root, err := os.UserConfigDir(); err == nil {
		dir := appdata.Dir(root, name)
		if err := os.MkdirAll(dir, 0o700); err != nil {
			log.Fatal(err)
		}
		mygo.App.SetPath(mygo.PathUserData, dir)
	}
	setupLog()
	a := &app{}
	mygo.App.SetActivationPolicy(mygo.ActivationPolicyAccessory)
	mygo.App.WhenReady(a.ready)
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
