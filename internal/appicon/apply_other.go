//go:build !darwin

package appicon

import "errors"

func Apply(name string, dark bool) error {
	return errors.New("application icons require macOS")
}
