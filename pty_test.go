package pty

import (
	"bytes"
	"io"
	"strings"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	p, err := New(24, 80, &ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "exit 0"},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer p.Close()

	if p.file == nil {
		t.Error("New() file is nil")
	}
	if p.cmd == nil {
		t.Error("New() cmd is nil")
	}

	rows, cols := p.Size()
	if rows != 24 {
		t.Errorf("New() rows = %v, want 24", rows)
	}
	if cols != 80 {
		t.Errorf("New() cols = %v, want 80", cols)
	}
}

func TestNew_WithEnv(t *testing.T) {
	p, err := New(24, 80, &ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "echo $TEST_VAR"},
		Env: map[string]string{
			"TEST_VAR": "hello",
		},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer p.Close()

	buf := make([]byte, 1024)
	n, err := p.Read(buf)
	if err != nil && err != io.EOF {
		t.Fatalf("Read() error = %v", err)
	}

	output := string(buf[:n])
	if !strings.Contains(output, "hello") {
		t.Errorf("Expected output to contain 'hello', got %q", output)
	}
}

func TestNew_InvalidProgram(t *testing.T) {
	_, err := New(24, 80, &ShellConfig{
		Program: "/nonexistent/program",
	})
	if err == nil {
		t.Error("New() expected error for invalid program")
	}
}

func TestPTY_ReadWrite(t *testing.T) {
	p, err := New(24, 80, &ShellConfig{
		Program: "/bin/cat",
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer p.Close()

	// Write to the PTY
	input := "test input\n"
	n, err := p.Write([]byte(input))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}
	if n != len(input) {
		t.Errorf("Write() n = %v, want %v", n, len(input))
	}

	// Read the echo back (PTY echoes input)
	buf := make([]byte, 1024)
	var output bytes.Buffer
	deadline := time.Now().Add(2 * time.Second)

	for time.Now().Before(deadline) {
		n, err := p.Read(buf)
		if err != nil {
			break
		}
		output.Write(buf[:n])
		if strings.Contains(output.String(), "test input") {
			break
		}
	}

	if !strings.Contains(output.String(), "test input") {
		t.Errorf("Read() output = %q, want to contain 'test input'", output.String())
	}
}

func TestPTY_Resize(t *testing.T) {
	p, err := New(24, 80, &ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "sleep 1"},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer p.Close()

	// Resize the PTY
	err = p.Resize(40, 120)
	if err != nil {
		t.Fatalf("Resize() error = %v", err)
	}

	rows, cols := p.Size()
	if rows != 40 {
		t.Errorf("Resize() rows = %v, want 40", rows)
	}
	if cols != 120 {
		t.Errorf("Resize() cols = %v, want 120", cols)
	}
}

func TestPTY_SetPixelSize(t *testing.T) {
	p, err := New(24, 80, &ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "sleep 1"},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer p.Close()

	err = p.SetPixelSize(800, 600)
	if err != nil {
		t.Fatalf("SetPixelSize() error = %v", err)
	}
}

func TestPTY_Size(t *testing.T) {
	p, err := New(30, 100, &ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "exit 0"},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer p.Close()

	rows, cols := p.Size()
	if rows != 30 {
		t.Errorf("Size() rows = %v, want 30", rows)
	}
	if cols != 100 {
		t.Errorf("Size() cols = %v, want 100", cols)
	}
}

func TestPTY_File(t *testing.T) {
	p, err := New(24, 80, &ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "exit 0"},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer p.Close()

	file := p.File()
	if file == nil {
		t.Error("File() returned nil")
	}
}

func TestPTY_Wait(t *testing.T) {
	p, err := New(24, 80, &ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "exit 0"},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer p.Close()

	err = p.Wait()
	if err != nil {
		t.Errorf("Wait() error = %v", err)
	}

	// Calling Wait again should be a no-op
	err = p.Wait()
	if err != nil {
		t.Errorf("Wait() second call error = %v", err)
	}
}

func TestPTY_Close(t *testing.T) {
	p, err := New(24, 80, &ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "sleep 10"},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	err = p.Close()
	if err != nil {
		t.Errorf("Close() error = %v", err)
	}

	// Calling Close again should be a no-op
	err = p.Close()
	if err != nil {
		t.Errorf("Close() second call error = %v", err)
	}
}

func TestPTY_ImplementsReadWriter(t *testing.T) {
	var _ io.ReadWriter = (*PTY)(nil)
}
