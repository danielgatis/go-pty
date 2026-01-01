package pty_test

import (
	"fmt"
	"io"
	"strings"

	"github.com/danielgatis/go-pty"
)

func Example() {
	// Create a new PTY running a simple command
	p, err := pty.New(24, 80, &pty.ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "echo hello"},
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer p.Close()

	// Read the output
	buf := make([]byte, 1024)
	n, err := p.Read(buf)
	if err != nil && err != io.EOF {
		fmt.Printf("Error: %v\n", err)
		return
	}

	output := strings.TrimSpace(string(buf[:n]))
	fmt.Println(output)
	// Output: hello
}

func ExampleNew() {
	// Create a PTY with custom environment variables
	p, err := pty.New(24, 80, &pty.ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "echo $MY_VAR"},
		Env: map[string]string{
			"MY_VAR": "custom_value",
		},
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer p.Close()

	buf := make([]byte, 1024)
	n, _ := p.Read(buf)
	output := strings.TrimSpace(string(buf[:n]))
	fmt.Println(output)
	// Output: custom_value
}

func ExamplePTY_Resize() {
	p, err := pty.New(24, 80, &pty.ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "sleep 1"},
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer p.Close()

	// Resize the terminal
	err = p.Resize(40, 120)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	rows, cols := p.Size()
	fmt.Printf("rows=%d, cols=%d\n", rows, cols)
	// Output: rows=40, cols=120
}

func ExamplePTY_Size() {
	p, err := pty.New(30, 100, &pty.ShellConfig{
		Program: "/bin/sh",
		Args:    []string{"-c", "exit 0"},
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}
	defer p.Close()

	rows, cols := p.Size()
	fmt.Printf("rows=%d, cols=%d\n", rows, cols)
	// Output: rows=30, cols=100
}
