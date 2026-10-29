//go:build !windows

package main

import (
	"os"
	"syscall"
)

func initTerminal() {}

// Replaces this process so the shell returns to the user's terminal on exit.
func run(bin string, args []string) error {
	return syscall.Exec(bin, args, os.Environ())
}
