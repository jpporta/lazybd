// Package bd is lazybd's single seam to beads: every read and write goes
// through a Runner that executes the bd CLI (see docs/adr/0001).
package bd

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
)

// Result is what one bd invocation produced.
type Result struct {
	Stdout   []byte
	Stderr   []byte
	ExitCode int
}

// Runner runs bd with the given arguments.
//
// Outcomes:
//
//	bd ran, exit status 0      -> Result, nil
//	bd ran, exit status != 0   -> Result with ExitCode and Stderr set, nil
//	bd could not be started    -> zero Result, error wrapping ErrNotRunnable
//	ctx cancelled while running -> zero Result, error wrapping ctx.Err()
type Runner interface {
	Run(ctx context.Context, args ...string) (Result, error)
}

// ErrNotRunnable means the bd binary could not be started at all, for
// example because it is not installed.
var ErrNotRunnable = errors.New("bd cannot be run")

// Exec runs the real bd binary.
type Exec struct {
	// Dir is the directory bd runs in; bd discovers the database from it.
	Dir string
	// Path is the bd binary to run; empty means "bd" looked up on PATH.
	Path string
	// Env is added to the inherited environment, later entries winning.
	Env []string
}

// Run executes bd with args in e.Dir.
func (e Exec) Run(ctx context.Context, args ...string) (Result, error) {
	path := e.Path
	if path == "" {
		path = "bd"
	}
	cmd := exec.CommandContext(ctx, path, args...)
	cmd.Dir = e.Dir
	if len(e.Env) > 0 {
		cmd.Env = append(os.Environ(), e.Env...)
	}
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err == nil {
		return Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes()}, nil
	}
	// A context that expires after bd exited cleanly did not cut the run short.
	if ctxErr := ctx.Err(); ctxErr != nil {
		return Result{}, fmt.Errorf("running bd %v: %w", args, ctxErr)
	}
	var exitErr *exec.ExitError
	switch {
	case errors.As(err, &exitErr):
		return Result{Stdout: stdout.Bytes(), Stderr: stderr.Bytes(), ExitCode: exitErr.ExitCode()}, nil
	default:
		return Result{}, fmt.Errorf("running bd %v: %w: %w", args, ErrNotRunnable, err)
	}
}
