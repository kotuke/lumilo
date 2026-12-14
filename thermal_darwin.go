package main

import (
	"log"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
	"github.com/egoist/mygo"
)

// Ask when the switch is turned on, before the first warning is needed.
// UNUserNotificationCenter throws outside an app bundle.
func requestThermalPermission(done func(bool)) {
	if !mygo.NotificationsSupported() {
		done(false)
		return
	}
	center := objc.ID(objc.GetClass("UNUserNotificationCenter")).Send(objc.RegisterName("currentNotificationCenter"))
	reply := objc.NewBlock(func(_ objc.Block, granted bool, err objc.ID) {
		done(granted && err == 0)
	})
	defer reply.Release()
	const soundAndAlert = 1<<1 | 1<<2
	center.Send(objc.RegisterName("requestAuthorizationWithOptions:completionHandler:"), uintptr(soundAndAlert), uintptr(reply))
}

func macThermalState() thermalState {
	info := objc.ID(objc.GetClass("NSProcessInfo")).Send(objc.RegisterName("processInfo"))
	return thermalState(info.Send(objc.RegisterName("thermalState")))
}

// Foundation posts on a background queue. Request main-queue delivery so
// the observer, server state changes and the timer all run on the UI thread.
func observeThermal(changed func()) func() {
	// Accessing thermalState before registration enables these notifications.
	macThermalState()
	p, err := purego.Dlsym(purego.RTLD_DEFAULT, "NSProcessInfoThermalStateDidChangeNotification")
	if err != nil {
		log.Println("thermal observer:", err)
		return nil
	}
	// The exported variable holds a pointer to an NSString constant.
	name := **(**objc.ID)(unsafe.Pointer(&p))
	center := objc.ID(objc.GetClass("NSNotificationCenter")).Send(objc.RegisterName("defaultCenter"))
	queue := objc.ID(objc.GetClass("NSOperationQueue")).Send(objc.RegisterName("mainQueue"))
	handler := objc.NewBlock(func(_ objc.Block, _ objc.ID) { changed() })
	defer handler.Release()
	token := center.Send(objc.RegisterName("addObserverForName:object:queue:usingBlock:"),
		uintptr(name), uintptr(0), uintptr(queue), uintptr(handler))
	return func() { center.Send(objc.RegisterName("removeObserver:"), uintptr(token)) }
}
