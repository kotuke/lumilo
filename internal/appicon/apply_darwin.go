package appicon

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

// Apply runs on the app's UI thread. Passing Moonlight explicitly removes
// the Finder override and restores the system-rendered Icon Composer icon.
func Apply(name string, dark bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	var data []byte
	if Normalize(name) != Moonlight {
		data, err = paddedPNG(PNG(name, dark))
		if err != nil {
			return err
		}
	}
	app := objc.ID(objc.GetClass("NSApplication")).Send(objc.RegisterName("sharedApplication"))
	return setIcon(app, bundlePath(exe), data)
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

// Finder's 512 px rendition has 50 px of padding on each side. Custom
// images get none, so expand the canvas while preserving all source pixels.
func paddedPNG(data []byte) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	const margin = 62 // 512 * 50 / (512 - 2*50)
	dst := image.NewNRGBA(src.Bounds().Inset(-margin))
	draw.Draw(dst, src.Bounds(), src, image.Point{}, draw.Src)
	var out bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.NoCompression}
	if err := enc.Encode(&out, dst); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

func setIcon(app objc.ID, bundle string, data []byte) error {
	var img objc.ID
	if len(data) > 0 {
		buf := objc.ID(objc.GetClass("NSData")).Send(objc.RegisterName("dataWithBytes:length:"),
			uintptr(unsafe.Pointer(&data[0])), uintptr(len(data)))
		runtime.KeepAlive(data)
		img = objc.ID(objc.GetClass("NSImage")).Send(objc.RegisterName("alloc")).Send(objc.RegisterName("initWithData:"), uintptr(buf))
		if img == 0 {
			return errors.New("invalid application icon")
		}
		defer img.Send(objc.RegisterName("release"))
	}
	if bundle != "" {
		// NSWorkspace writes Finder metadata at the bundle root. It does
		// not overwrite the signed resources inside Contents.
		path := objc.ID(objc.GetClass("NSString")).Send(objc.RegisterName("stringWithUTF8String:"), bundle)
		ws := objc.ID(objc.GetClass("NSWorkspace")).Send(objc.RegisterName("sharedWorkspace"))
		if !objc.Send[bool](ws, objc.RegisterName("setIcon:forFile:options:"), uintptr(img), uintptr(path), uintptr(0)) {
			return errors.New("Finder could not change the application icon")
		}
	}
	app.Send(objc.RegisterName("setApplicationIconImage:"), uintptr(img))
	return nil
}
