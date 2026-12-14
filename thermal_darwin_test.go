package main

import (
	"runtime"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

// Exercise the native bridge without changing the Mac's thermal state or
// asking for permission to show notifications.
func TestThermalObserver(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	lib, err := purego.Dlopen("/System/Library/Frameworks/Foundation.framework/Foundation", purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		t.Fatal(err)
	}
	defer purego.Dlclose(lib)
	pool := objc.ID(objc.GetClass("NSAutoreleasePool")).Send(objc.RegisterName("new"))
	defer pool.Send(objc.RegisterName("drain"))
	if state := macThermalState(); state < nominal || state > critical {
		t.Fatalf("unknown thermal state %d", state)
	}
	stop := observeThermal(func() {})
	if stop == nil {
		t.Fatal("thermal observer unavailable")
	}
	stop()
}
