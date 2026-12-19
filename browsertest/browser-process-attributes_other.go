//go:build !linux

package main

import "syscall"

// browserProcessAttributes puts the browser in its own process group, so
// browserStop reaches the GPU, renderer and utility processes it starts.
func browserProcessAttributes() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{Setpgid: true}
}
