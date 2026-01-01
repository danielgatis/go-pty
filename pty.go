// Package pty provides a simple interface for creating and managing
// pseudo-terminals (PTY) in Go. It wraps the underlying PTY operations
// and provides a clean API for spawning processes with terminal emulation.
package pty

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"sync"

	"github.com/creack/pty"
)

// ShellConfig holds the configuration for the shell process to be spawned.
type ShellConfig struct {
	// Program is the path to the executable to run.
	Program string
	// Args are the command-line arguments to pass to the program.
	Args []string
	// Env is a map of additional environment variables to set.
	// These are merged with the current environment.
	Env map[string]string
}

// PTY represents a pseudo-terminal with an associated process.
// It implements io.ReadWriter for convenient I/O operations.
type PTY struct {
	mu          sync.Mutex
	cmd         *exec.Cmd
	file        *os.File
	rows        uint16
	cols        uint16
	pixelWidth  uint16
	pixelHeight uint16
	waited      bool
	closeOnce   sync.Once
}

// New creates a new PTY with the specified dimensions and shell configuration.
// It starts the process immediately and returns a PTY ready for I/O.
//
// The rows and cols parameters specify the initial terminal size in characters.
// The shellCfg parameter provides the program to run and its configuration.
//
// Returns an error if the PTY cannot be created or the process fails to start.
func New(rows, cols uint16, shellCfg *ShellConfig) (*PTY, error) {
	cmd := exec.Command(shellCfg.Program, shellCfg.Args...)
	cmd.Env = os.Environ()
	for k, v := range shellCfg.Env {
		cmd.Env = append(cmd.Env, k+"="+v)
	}

	file, err := pty.StartWithSize(cmd, &pty.Winsize{
		Rows: rows,
		Cols: cols,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to start PTY: %w", err)
	}

	return &PTY{
		cmd:  cmd,
		file: file,
		rows: rows,
		cols: cols,
	}, nil
}

// Read reads data from the PTY into b.
// It implements the io.Reader interface.
func (p *PTY) Read(b []byte) (int, error) {
	return p.file.Read(b)
}

// Write writes data to the PTY from b.
// It implements the io.Writer interface.
func (p *PTY) Write(b []byte) (int, error) {
	return p.file.Write(b)
}

// Resize changes the terminal size to the specified dimensions.
// This sends a SIGWINCH signal to the process to notify it of the size change.
func (p *PTY) Resize(rows, cols uint16) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.rows = rows
	p.cols = cols

	return pty.Setsize(p.file, &pty.Winsize{
		Rows: rows,
		Cols: cols,
		X:    p.pixelWidth,
		Y:    p.pixelHeight,
	})
}

// SetPixelSize sets the pixel dimensions of the terminal.
// This is useful for applications that need to know the exact pixel size
// for rendering graphics or calculating font metrics.
func (p *PTY) SetPixelSize(width, height uint16) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.pixelWidth = width
	p.pixelHeight = height

	return pty.Setsize(p.file, &pty.Winsize{
		Rows: p.rows,
		Cols: p.cols,
		X:    width,
		Y:    height,
	})
}

// Size returns the current terminal size in rows and columns.
func (p *PTY) Size() (rows, cols uint16) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.rows, p.cols
}

// Close closes the PTY file descriptor and kills the associated process.
// It is safe to call Close multiple times; subsequent calls are no-ops.
func (p *PTY) Close() error {
	var err error
	p.closeOnce.Do(func() {
		p.mu.Lock()
		if p.file != nil {
			err = p.file.Close()
			p.file = nil
		}
		if p.cmd != nil && p.cmd.Process != nil {
			_ = p.cmd.Process.Kill()
		}
		p.mu.Unlock()
	})
	return err
}

// File returns the underlying os.File for the PTY.
// This can be used for advanced operations not covered by the PTY API.
func (p *PTY) File() *os.File {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.file
}

// Wait waits for the process to exit and returns its exit status.
// It is safe to call Wait multiple times; subsequent calls return nil.
func (p *PTY) Wait() error {
	p.mu.Lock()
	if p.waited || p.cmd == nil {
		p.mu.Unlock()
		return nil
	}
	cmd := p.cmd
	p.mu.Unlock()

	err := cmd.Wait()

	p.mu.Lock()
	p.waited = true
	p.mu.Unlock()

	return err
}

var _ io.ReadWriter = (*PTY)(nil)
