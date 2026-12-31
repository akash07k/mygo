//go:build windows && (amd64 || arm64)

package windows

import (
	"os"
	"path/filepath"
	"strings"
)

// Starting at login is a value in the Run key of the user. Task Manager's
// Startup page turns it off without removing it, in StartupApproved.

const (
	runKey      = `Software\Microsoft\Windows\CurrentVersion\Run`
	approvedKey = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run`
)

func loginCommand(arg string) (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if real, err := filepath.EvalSymlinks(exe); err == nil {
		exe = real
	}
	return `"` + exe + `" ` + arg, nil
}

func (a appController) SetOpenAtLogin(open bool, id, _, name, arg string) error {
	if !open {
		if err := regDeleteValue(hkeyCurrentUser, runKey, id); err != nil {
			return err
		}
		return regDeleteValue(hkeyCurrentUser, approvedKey, id)
	}
	cmd, err := loginCommand(arg)
	if err != nil {
		return err
	}
	if err := regSet(hkeyCurrentUser, runKey, id, cmd); err != nil {
		return err
	}
	// Turned off in Task Manager earlier: the app asks for it again now.
	return regDeleteValue(hkeyCurrentUser, approvedKey, id)
}

func (a appController) OpenAtLogin(id, _, name, arg string) bool {
	open, _ := a.OpenAtLoginState(id, "", name, arg)
	return open
}

func (a appController) OpenAtLoginState(id, _, name, arg string) (bool, error) {
	cmd, err := loginCommand(arg)
	if err != nil {
		return false, err
	}
	return startupEnabled(id, cmd,
		func(name string) (string, bool, error) {
			return regGetState(hkeyCurrentUser, runKey, name)
		},
		func(name string) ([]byte, bool, error) {
			return regGetBytesState(hkeyCurrentUser, approvedKey, name)
		},
	)
}

func startupEnabled(
	id, command string,
	run func(string) (string, bool, error),
	approved func(string) ([]byte, bool, error),
) (bool, error) {
	got, ok, err := run(id)
	if err != nil || !ok || !strings.EqualFold(got, command) {
		return false, err
	}
	// The first byte is odd when the entry is turned off.
	state, ok, err := approved(id)
	if err != nil {
		return false, err
	}
	return !ok || len(state) == 0 || state[0]&1 == 0, nil
}

// OpenedAtLogin reports false: the Run entry passes the login argument
// instead.
func (a appController) OpenedAtLogin() bool { return false }
