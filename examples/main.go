// Example demonstrates how to use the go-pty package to create
// an interactive pseudo-terminal session.
package main

import (
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/danielgatis/go-pty"
	"golang.org/x/term"
)

func main() {
	// Get the user's default shell
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/sh"
	}

	// Create a new PTY with the current terminal size
	rows, cols := getTerminalSize()
	p, err := pty.New(rows, cols, &pty.ShellConfig{
		Program: shell,
		Env: map[string]string{
			"TERM": "xterm-256color",
		},
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error creating PTY: %v\n", err)
		os.Exit(1)
	}
	defer p.Close()

	// Put the terminal in raw mode
	oldState, err := term.MakeRaw(int(os.Stdin.Fd()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error setting raw mode: %v\n", err)
		os.Exit(1)
	}
	defer term.Restore(int(os.Stdin.Fd()), oldState)

	// Handle window resize signals
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGWINCH)
	go func() {
		for range sigCh {
			rows, cols := getTerminalSize()
			_ = p.Resize(rows, cols)
		}
	}()

	// Copy stdin to PTY
	go func() {
		_, _ = io.Copy(p, os.Stdin)
	}()

	// Copy PTY to stdout
	_, _ = io.Copy(os.Stdout, p)

	// Wait for the process to exit
	_ = p.Wait()
}

func getTerminalSize() (rows, cols uint16) {
	width, height, err := term.GetSize(int(os.Stdout.Fd()))
	if err != nil {
		return 24, 80 // Default size
	}
	return uint16(height), uint16(width)
}
