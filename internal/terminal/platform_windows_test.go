package terminal

import "testing"

func TestCtrlCStopsACommandEvenWhenTheAgentWasStartedIgnoringIt(t *testing.T) {
	if ok, _, err := setConsoleCtrlHandler.Call(0, ctrlCIgnored); ok == 0 {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _, _ = setConsoleCtrlHandler.Call(0, ctrlCHeeded) })
	m := NewManager()
	defer m.CloseAll()
	term, err := m.Start(Spec{Title: "test", Command: "ping.exe", Args: []string{"-n", "60", "127.0.0.1"}})
	if err != nil {
		t.Fatal(err)
	}
	if !ignoresCtrlC() {
		t.Error("the agent no longer ignores Ctrl+C")
	}
	replay, output, detach := term.Attach()
	defer detach()
	readUntil(t, output, replay, "127.0.0.1")

	if err := term.Write([]byte("\x03")); err != nil {
		t.Fatal(err)
	}

	waitDone(t, term)
}
