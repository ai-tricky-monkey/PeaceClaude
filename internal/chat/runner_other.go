//go:build windows

package chat

import "os/exec"

func setProcessGroup(_ *exec.Cmd) {}

func signalProcessTree(cmd *exec.Cmd, kill bool) {
	if cmd == nil || cmd.Process == nil {
		return
	}
	if kill {
		_ = cmd.Process.Kill()
	}
}
