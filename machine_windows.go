package licensing

import (
	"errors"
	"syscall"
	"unsafe"
)

// keyWow64_64Key reads the 64-bit registry view from 32-bit processes too.
const keyWow64_64Key = 0x0100

// machineID reads HKLM\SOFTWARE\Microsoft\Cryptography\MachineGuid through the
// standard library syscall wrappers (pure Go, no cgo, no extra module).
func machineID() (string, error) {
	path, err := syscall.UTF16PtrFromString(`SOFTWARE\Microsoft\Cryptography`)
	if err != nil {
		return "", err
	}
	var h syscall.Handle
	if err := syscall.RegOpenKeyEx(syscall.HKEY_LOCAL_MACHINE, path, 0, syscall.KEY_READ|keyWow64_64Key, &h); err != nil {
		return "", err
	}
	defer syscall.RegCloseKey(h)
	name, _ := syscall.UTF16PtrFromString("MachineGuid")
	var typ, n uint32
	if err := syscall.RegQueryValueEx(h, name, nil, &typ, nil, &n); err != nil {
		return "", err
	}
	if typ != syscall.REG_SZ || n < 2 {
		return "", errors.New("MachineGuid has an unexpected type")
	}
	buf := make([]uint16, n/2+1)
	if err := syscall.RegQueryValueEx(h, name, nil, &typ, (*byte)(unsafe.Pointer(&buf[0])), &n); err != nil {
		return "", err
	}
	s := syscall.UTF16ToString(buf)
	if s == "" {
		return "", errors.New("empty MachineGuid")
	}
	return s, nil
}
