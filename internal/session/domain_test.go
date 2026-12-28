package session

import "testing"

func TestSameDomain(t *testing.T) {
	tests := []struct {
		a, b string
		want bool
	}{
		{"win32:laptop", "win32:laptop", true},
		{"win32:LAPTOP", "win32:laptop", true},
		{"linux:laptop.home.lan", "linux:laptop", true},
		{"linux:laptop", "win32:laptop", false},
		{"linux:container", "linux:laptop", false},
		{linuxDomain("abc\n", "pid:[4026531836]"), "linux:abc:pid:[4026531836]", true},
		{linuxDomain("", "pid:[4026531836]"), "linux::pid:[4026531836]", true},
		{linuxDomain("abc", "pid:[4026531836]"), "linux:abc:pid:[4026532696]", false},
		{linuxDomain("abc", "pid:[4026531836]"), "linux:def:pid:[4026531836]", false},
		{"odd", "odd", true},
		{"odd", "win32:laptop", false},
	}
	for _, tt := range tests {
		if got := sameDomain(tt.a, tt.b); got != tt.want {
			t.Errorf("sameDomain(%q, %q) = %t, want %t", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestListSkipsSessionsOfAnotherPidNamespace(t *testing.T) {
	home := t.TempDir()
	writeSessionFile(t, home, ".claude", "100.json", `{"pid":100,"sessionId":"here","pidDomain":"win32:laptop"}`)
	writeSessionFile(t, home, ".claude", "200.json", `{"pid":200,"sessionId":"container","pidDomain":"linux:devbox"}`)
	writeSessionFile(t, home, ".claude", "300.json", `{"pid":300,"sessionId":"unmarked"}`)

	got, err := Lister{Home: home, Domain: "win32:laptop", Alive: everyProcessAlive}.List(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	if len(got) != 2 || got[0].ID != "here" || got[1].ID != "unmarked" {
		t.Fatalf("got %+v, want the sessions of this machine and the unmarked one", got)
	}
}
