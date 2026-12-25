package session

import (
	"os"
	"runtime"
	"strings"
)

// Claude Code names the pid namespace of a session "<Node platform>:<hostname>", such as "win32:laptop".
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

func sameDomain(a, b string) bool {
	platformA, hostA, okA := strings.Cut(a, ":")
	platformB, hostB, okB := strings.Cut(b, ":")
	if !okA || !okB {
		return a == b
	}
	shortA, _, _ := strings.Cut(hostA, ".")
	shortB, _, _ := strings.Cut(hostB, ".")
	return platformA == platformB && strings.EqualFold(shortA, shortB)
}
