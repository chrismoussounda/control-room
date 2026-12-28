package session

import "strings"

func linuxDomain(machineID, namespace string) string {
	return "linux:" + strings.TrimSpace(machineID) + ":" + namespace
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
