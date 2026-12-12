package service

import "errors"

var errWindowsOnly = errors.New("service installation commands are only available on Windows")
