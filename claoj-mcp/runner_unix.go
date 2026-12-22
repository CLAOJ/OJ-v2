//go:build !windows

package main

import (
	"os"
	"os/exec"
	"syscall"
)

// setProcAttrs starts the child in its own process group, so killTree can stop
// the child together with everything it started.
func setProcAttrs(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
}

// killTree stops the child and everything in its process group. The child is
// the group leader, so its pid is the group id.
func killTree(p *os.Process) {
	if p == nil {
		return
	}
	_ = syscall.Kill(-p.Pid, syscall.SIGKILL)
}
