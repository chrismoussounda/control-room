package session

import "os"

// HostDomain is the pidDomain that Claude Code writes in the sessions of this machine:
// "linux:<machine id>:<pid namespace>", with nothing for a machine id that cannot be read.
func HostDomain() string {
	namespace, err := os.Readlink("/proc/self/ns/pid")
	if err != nil {
		return ""
	}
	id, _ := os.ReadFile("/etc/machine-id")
	return linuxDomain(string(id), namespace)
}
