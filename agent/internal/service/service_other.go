//go:build !windows

package service

import "errors"

func IsWindowsService() bool {
	return false
}

func Run(_, _, _ string) error {
	return errors.New("windows service mode is only available on Windows")
}
