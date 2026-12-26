package terminal

import "os/exec"

func DefaultShell() []string {
	for _, name := range []string{"pwsh.exe", "powershell.exe"} {
		if path, err := exec.LookPath(name); err == nil {
			return []string{path, "-NoLogo"}
		}
	}
	return []string{"cmd.exe"}
}
