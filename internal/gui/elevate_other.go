//go:build !linux && !windows

package gui

func ensureElevated() (bool, error) {
	return true, nil
}
