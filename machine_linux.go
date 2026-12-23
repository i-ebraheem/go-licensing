package licensing

import (
	"errors"
	"os"
	"strings"
)

// machineID reads the systemd/dbus machine ID.
func machineID() (string, error) {
	for _, p := range []string{"/etc/machine-id", "/var/lib/dbus/machine-id"} {
		if b, err := os.ReadFile(p); err == nil {
			if s := strings.TrimSpace(string(b)); s != "" {
				return s, nil
			}
		}
	}
	return "", errors.New("no machine-id")
}
