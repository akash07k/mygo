//go:build windows && (amd64 || arm64)

package windows

import (
	"fmt"
	"syscall"
	"unsafe"
)

// Registry access for the settings of the current user.

const (
	keySetValue = 0x0002
	regSz       = 1
)

// regGet reads a string value, reporting whether it exists.
func regGet(root uintptr, path, name string) (string, bool) {
	data, ok, _ := regGetState(root, path, name)
	return data, ok
}

// regGetState reads a string value and distinguishes a missing value from a
// registry access error.
func regGetState(root uintptr, path, name string) (string, bool, error) {
	data, ok, err := regGetBytesState(root, path, name)
	if err != nil || !ok {
		return "", ok, err
	}
	buf := make([]uint16, len(data)/2)
	for i := range buf {
		buf[i] = uint16(data[2*i]) | uint16(data[2*i+1])<<8
	}
	return syscall.UTF16ToString(buf), true, nil
}

// regGetBytes reads a value as it is stored. The legacy callers of this
// helper treat any access error as a missing value.
func regGetBytes(root uintptr, path, name string) ([]byte, bool) {
	data, ok, _ := regGetBytesState(root, path, name)
	return data, ok
}

// regGetBytesState reads a value as it is stored and distinguishes a missing
// key or value from an error.
func regGetBytesState(root uintptr, path, name string) ([]byte, bool, error) {
	var key uintptr
	if r, _, _ := procRegOpenKeyExW.Call(root, uintptr(unsafe.Pointer(u16(path))), 0, keyQueryValue, uintptr(unsafe.Pointer(&key))); r != 0 {
		err := syscall.Errno(r)
		if err == syscall.ERROR_FILE_NOT_FOUND || err == syscall.ERROR_PATH_NOT_FOUND {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("mygo: cannot open registry key %s: %w", path, err)
	}
	defer procRegCloseKey.Call(key)
	var size uint32
	if r, _, _ := procRegQueryValueExW.Call(key, uintptr(unsafe.Pointer(u16(name))), 0, 0, 0, uintptr(unsafe.Pointer(&size))); r != 0 {
		err := syscall.Errno(r)
		if err == syscall.ERROR_FILE_NOT_FOUND || err == syscall.ERROR_PATH_NOT_FOUND {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("mygo: cannot read registry value %s\\%s: %w", path, name, err)
	}
	data := make([]byte, size)
	if size > 0 {
		if r, _, _ := procRegQueryValueExW.Call(key, uintptr(unsafe.Pointer(u16(name))), 0, 0, uintptr(unsafe.Pointer(&data[0])), uintptr(unsafe.Pointer(&size))); r != 0 {
			return nil, false, fmt.Errorf("mygo: cannot read registry value %s\\%s: %w", path, name, syscall.Errno(r))
		}
	}
	return data[:size], true, nil
}

// regSet writes a string value, creating the key.
func regSet(root uintptr, path, name, value string) error {
	var key uintptr
	if r, _, _ := procRegCreateKeyExW.Call(root, uintptr(unsafe.Pointer(u16(path))), 0, 0, 0, keySetValue, 0, uintptr(unsafe.Pointer(&key)), 0); r != 0 {
		return fmt.Errorf("mygo: cannot create registry key %s: %w", path, syscall.Errno(r))
	}
	defer procRegCloseKey.Call(key)
	data := u16(value)
	size := (len(syscall.StringToUTF16(value))) * 2 // with the terminating NUL
	if r, _, _ := procRegSetValueExW.Call(key, uintptr(unsafe.Pointer(u16(name))), 0, regSz, uintptr(unsafe.Pointer(data)), uintptr(size)); r != 0 {
		return fmt.Errorf("mygo: cannot write registry value %s\\%s: %w", path, name, syscall.Errno(r))
	}
	return nil
}

// regDeleteValue removes a value; a missing one is not an error.
func regDeleteValue(root uintptr, path, name string) error {
	var key uintptr
	if r, _, _ := procRegOpenKeyExW.Call(root, uintptr(unsafe.Pointer(u16(path))), 0, keySetValue, uintptr(unsafe.Pointer(&key))); r != 0 {
		if errno := syscall.Errno(r); errno == syscall.ERROR_FILE_NOT_FOUND || errno == syscall.ERROR_PATH_NOT_FOUND {
			return nil
		}
		return fmt.Errorf("mygo: cannot open registry key %s: %w", path, syscall.Errno(r))
	}
	defer procRegCloseKey.Call(key)
	if r, _, _ := procRegDeleteValueW.Call(key, uintptr(unsafe.Pointer(u16(name)))); r != 0 && syscall.Errno(r) != syscall.ERROR_FILE_NOT_FOUND {
		return fmt.Errorf("mygo: cannot delete registry value %s\\%s: %w", path, name, syscall.Errno(r))
	}
	return nil
}

// regDeleteTree removes a key and everything in it.
func regDeleteTree(root uintptr, path string) error {
	if r, _, _ := procRegDeleteTreeW.Call(root, uintptr(unsafe.Pointer(u16(path)))); r != 0 && syscall.Errno(r) != syscall.ERROR_FILE_NOT_FOUND {
		return fmt.Errorf("mygo: cannot delete registry key %s: %w", path, syscall.Errno(r))
	}
	return nil
}
