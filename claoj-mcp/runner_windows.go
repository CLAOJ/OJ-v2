//go:build windows

package main

import (
	"context"
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

// setProcAttrs hides the child's window: a program run for a test should not
// pop up a console window.
func setProcAttrs(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

// killTree stops the child and its children with taskkill, which walks the
// whole tree from the pid. When taskkill cannot be used, the child itself is
// killed.
func killTree(p *os.Process) {
	if p == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), treeKillTimeout)
	defer cancel()
	err := exec.CommandContext(ctx, "taskkill", "/T", "/F", "/PID", strconv.Itoa(p.Pid)).Run()
	if err != nil {
		_ = p.Kill()
	}
}
