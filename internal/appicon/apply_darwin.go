// Package appicon clears the custom app icon that earlier versions of
// Syntha could set: the bundle's Icon Composer icon is now the only one.
package appicon

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/ebitengine/purego/objc"
)

// Reset runs on the app's UI thread. It removes the Finder override that
// earlier versions wrote at the bundle root for the Lilac Mist and Phosphor
// icons, and gives the app back the system-rendered Icon Composer icon.
func Reset() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
	return setIcon(app, bundlePath(exe))
}

// A plain Go binary has no app bundle. Never set an icon on its directory.
func bundlePath(exe string) string {
	dir := filepath.Dir(exe)
	contents := filepath.Dir(dir)
	root := filepath.Dir(contents)
	if filepath.Base(dir) != "MacOS" || filepath.Base(contents) != "Contents" || filepath.Ext(root) != ".app" {
		return ""
	}
	return root
}

func setIcon(app objc.ID, bundle string) error {
	var img objc.ID // nil: no custom icon
	if bundle != "" {
		// NSWorkspace removes the Finder metadata at the bundle root; the
		// signed resources inside Contents were never touched.
		path := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), bundle)
		ws := objc.ID(objc.GetClass("NSWorkspace")).Send(objc.RegisterName("sharedWorkspace"))
		if !objc.Send[bool](ws, objc.RegisterName("setIcon:forFile:options:"), uintptr(img), uintptr(path), uintptr(0)) {
			return errors.New("Finder could not reset the application icon")
		}
	}
	app.Send(objc.RegisterName("setApplicationIconImage:"), uintptr(img))
	return nil
}
