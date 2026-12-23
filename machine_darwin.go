package licensing

import (
	"errors"
	"os/exec"
	"regexp"
)

var ioregUUID = regexp.MustCompile(`"IOPlatformUUID"\s*=\s*"([^"]+)"`)

// machineID reads IOPlatformUUID through ioreg.
func machineID() (string, error) {
	out, err := exec.Command("/usr/sbin/ioreg", "-rd1", "-c", "IOPlatformExpertDevice").Output()
	if err != nil {
		return "", err
	}
	if m := ioregUUID.FindSubmatch(out); m != nil {
		return string(m[1]), nil
	}
	return "", errors.New("IOPlatformUUID not found")
}
