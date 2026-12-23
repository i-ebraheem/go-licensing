//go:build !linux && !windows && !darwin

package licensing

import "errors"

func machineID() (string, error) { return "", errors.New("machine ID not supported on this OS") }
