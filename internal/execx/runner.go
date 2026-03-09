package execx

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sync"
)

// StreamEvent is emitted by RunStreaming for progress/log updates.
type StreamEvent struct {
	Stream   string
	Line     string
	Err      error
	Done     bool
	ExitCode int
}

// Runner abstracts command execution for real runs and tests.
type Runner interface {
	RunOutput(ctx context.Context, binary string, args []string) (stdout string, stderr string, err error)
	RunStreaming(ctx context.Context, binary string, args []string) (<-chan StreamEvent, error)
}

// OSRunner executes processes via os/exec.
type OSRunner struct{}

// RunOutput executes a command and collects stdout/stderr.
func (OSRunner) RunOutput(ctx context.Context, binary string, args []string) (string, string, error) {
	cmd := exec.CommandContext(ctx, binary, args...)
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}

// RunStreaming executes a command and emits stdout/stderr lines plus a final done event.
func (OSRunner) RunStreaming(ctx context.Context, binary string, args []string) (<-chan StreamEvent, error) {
	cmd := exec.CommandContext(ctx, binary, args...)

	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("create stdout pipe: %w", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return nil, fmt.Errorf("create stderr pipe: %w", err)
	}

	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start command: %w", err)
	}

	events := make(chan StreamEvent, 64)
	var wg sync.WaitGroup
	wg.Add(2)

	go scanPipe(stdout, "stdout", events, &wg)
	go scanPipe(stderr, "stderr", events, &wg)

	go func() {
		wg.Wait()
		waitErr := cmd.Wait()
		events <- StreamEvent{
			Stream:   "system",
			Done:     true,
			Err:      waitErr,
			ExitCode: exitCode(waitErr),
		}
		close(events)
	}()

	return events, nil
}

func scanPipe(reader io.Reader, stream string, out chan<- StreamEvent, wg *sync.WaitGroup) {
	defer wg.Done()

	scanner := bufio.NewScanner(reader)
	buffer := make([]byte, 0, 64*1024)
	scanner.Buffer(buffer, 1024*1024)
	for scanner.Scan() {
		out <- StreamEvent{Stream: stream, Line: scanner.Text()}
	}
	if err := scanner.Err(); err != nil {
		out <- StreamEvent{Stream: stream, Err: err}
	}
}

func exitCode(err error) int {
	if err == nil {
		return 0
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return -1
}
