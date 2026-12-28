//go:build !linux

package session

import (
	"os"
	"runtime"
)

// HostDomain is the pidDomain that Claude Code writes in the sessions of this machine:
// "<Node platform>:<hostname>", such as "win32:laptop".
func HostDomain() string {
	host, err := os.Hostname()
	if err != nil {
		return ""
	}
	platform := runtime.GOOS
	if platform == "windows" {
		platform = "win32"
	}
	return platform + ":" + host
}
