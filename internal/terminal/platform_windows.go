package terminal

import "os"

// Closing the pseudo-console is the hang-up on Windows: it sends CTRL_CLOSE_EVENT to every attached program.
func hangUp(*os.Process) {}

func killTree(process *os.Process) {
	_ = process.Kill()
}

func terminalEnviron(environ []string) []string { return environ }
