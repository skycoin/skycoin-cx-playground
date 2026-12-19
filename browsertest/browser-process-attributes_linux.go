package main

import "syscall"

// browserProcessAttributes puts the browser in its own process group, so
// browserStop reaches the GPU, renderer and utility processes it starts.
// Pdeathsig sends it SIGTERM if browsertest dies before browserStop runs.
func browserProcessAttributes() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGTERM}
}
