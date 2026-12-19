package mdtoc

import (
	"errors"
	"io"
	"strings"
	"testing"
	"time"
)

// This file covers issue #138: file-backed commands must not hang when stdin
// is a pipe that stays open without ever receiving data, while the mixed-input
// guard from #55 must keep rejecting real piped content.

// idlePipeDeadline is the upper bound a test waits for a command that probes
// an idle pipe. It is far above the shortened probe timeout so slow CI machines
// do not flake, but low enough to fail fast when the probe blocks again.
const idlePipeDeadline = 5 * time.Second

// testProbeTimeout shortens the probe in tests so idle-pipe cases stay fast.
const testProbeTimeout = 20 * time.Millisecond

// runWithIdlePipe runs one CLI invocation whose stdin is an io.Pipe that is
// never written to and stays open until the test ends. It fails the test if
// the command does not return within idlePipeDeadline.
func runWithIdlePipe(t *testing.T, fs *countingFileSystem, args ...string) (string, int, error) {
	t.Helper()
	pipeReader, pipeWriter := io.Pipe()
	// Closing the writer at the end releases the probe goroutine that is still
	// blocked in Read after the timeout, so no goroutine outlives the test.
	t.Cleanup(func() { pipeWriter.Close() })

	var stdout, stderr strings.Builder
	runner := newRunnerWithFS(pipeReader, &stdout, &stderr, BuildInfo{}, false, fs)
	runner.stdinProbeTimeout = testProbeTimeout

	type outcome struct {
		exitCode int
		err      error
	}
	done := make(chan outcome, 1)
	go func() {
		exitCode, err := runner.Run(args)
		done <- outcome{exitCode, err}
	}()
	select {
	case result := <-done:
		return stdout.String(), result.exitCode, result.err
	case <-time.After(idlePipeDeadline):
		t.Fatalf("Run(%v) blocked on an idle stdin pipe for more than %v", args, idlePipeDeadline)
		return "", 0, nil
	}
}

// TestIdleStdinPipeDoesNotBlockFileCommands verifies the #138 fix for every
// file-backed command and for both file spellings: the command returns and
// processes the file as if stdin were empty.
func TestIdleStdinPipeDoesNotBlockFileCommands(t *testing.T) {
	const path = "doc.md"
	const plain = "# Title\n\n## Intro\n"
	generated, _, err := Generate(plain, DefaultOptions())
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}

	cases := []struct {
		name     string
		input    string
		args     []string
		wantExit int
		// want is the expected file content after the command; empty skips
		// the content check (strip output is covered by other tests).
		want string
	}{
		{name: "root positional", input: plain, args: []string{path}, want: generated},
		{name: "root --file", input: plain, args: []string{"--file", path}, want: generated},
		{name: "root -f", input: plain, args: []string{"-f", path}, want: generated},
		{name: "generate", input: plain, args: []string{"generate", path}, want: generated},
		{name: "generate -f", input: plain, args: []string{"generate", "-f", path}, want: generated},
		{name: "strip", input: generated, args: []string{"strip", path}},
		{name: "check", input: generated, args: []string{"check", path}, want: generated},
		{name: "check --file=", input: generated, args: []string{"check", "--file=" + path}, want: generated},
		{name: "root --update-only", input: plain, args: []string{"--update-only", path}, want: plain},
		{name: "check --update-only", input: plain, args: []string{"check", path, "--update-only"}, want: plain},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			fs := newCountingFileSystem(map[string]string{path: tc.input})
			stdout, exitCode, err := runWithIdlePipe(t, fs, tc.args...)
			if err != nil || exitCode != tc.wantExit {
				t.Fatalf("exit=%d err=%v, want %d", exitCode, err, tc.wantExit)
			}
			if stdout != "" {
				t.Fatalf("file command wrote to stdout: %q", stdout)
			}
			if tc.want != "" && fs.fileString(path) != tc.want {
				t.Fatalf("file content:\n%s\nwant:\n%s", fs.fileString(path), tc.want)
			}
		})
	}
}

// TestIdleStdinPipeLeavesStdinModeBlocking pins the intended scope of #138:
// without a file, stdin is the selected input and mdtoc must keep reading
// until EOF instead of giving up after the probe timeout.
func TestIdleStdinPipeLeavesStdinModeBlocking(t *testing.T) {
	pipeReader, pipeWriter := io.Pipe()
	var stdout, stderr strings.Builder
	runner := newRunnerWithFS(pipeReader, &stdout, &stderr, BuildInfo{}, false, newCountingFileSystem(nil))
	runner.stdinProbeTimeout = testProbeTimeout

	done := make(chan error, 1)
	go func() {
		_, err := runner.Run([]string{"--update-only"})
		done <- err
	}()

	// Deliver the document only after several probe timeouts have passed.
	time.Sleep(5 * testProbeTimeout)
	select {
	case err := <-done:
		t.Fatalf("stdin mode returned before input arrived: err=%v", err)
	default:
	}
	const doc = "# Late\n"
	if _, err := io.WriteString(pipeWriter, doc); err != nil {
		t.Fatalf("write to pipe: %v", err)
	}
	pipeWriter.Close()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run error: %v", err)
		}
	case <-time.After(idlePipeDeadline):
		t.Fatalf("stdin mode did not finish after EOF")
	}
	if stdout.String() != doc {
		t.Fatalf("stdout = %q, want %q", stdout.String(), doc)
	}
}

// TestStdinProbeStillDetectsMixedInput verifies that the #55 guard keeps
// working with the bounded probe, for positional and --file spellings.
func TestStdinProbeStillDetectsMixedInput(t *testing.T) {
	const path = "doc.md"
	for _, args := range [][]string{{path}, {"--file", path}, {"check", path}, {"generate", "-f", path}, {"--update-only", path}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			fs := newCountingFileSystem(map[string]string{path: "# T\n"})
			_, _, exitCode, err := runUpdateOnly(t, fs, "# piped\n", false, args...)
			if exitCode != 1 || err == nil {
				t.Fatalf("exit=%d err=%v, want mixed-input error", exitCode, err)
			}
			if !strings.Contains(err.Error(), "input source") && !strings.Contains(err.Error(), "piped stdin") {
				t.Fatalf("unexpected error: %v", err)
			}
			if fs.writes != 0 {
				t.Fatalf("file was written despite mixed input")
			}
		})
	}
}

// slowReader delivers its data only after a delay, modelling a writer that is
// slower than the probe timeout.
type slowReader struct {
	delay time.Duration
	data  string
	done  bool
}

// Read waits once for the configured delay and then returns all data.
func (s *slowReader) Read(p []byte) (int, error) {
	if s.done {
		return 0, io.EOF
	}
	time.Sleep(s.delay)
	s.done = true
	return copy(p, s.data), nil
}

// TestStdinProbeTimeoutTreatsLateDataAsEmpty documents the accepted trade-off
// of #138: a writer that stays silent longer than the probe timeout is not
// detected as mixed input, and the explicitly selected file wins.
func TestStdinProbeTimeoutTreatsLateDataAsEmpty(t *testing.T) {
	const path = "doc.md"
	fs := newCountingFileSystem(map[string]string{path: "# T\n\n## A\n"})
	var stdout, stderr strings.Builder
	runner := newRunnerWithFS(&slowReader{delay: 10 * testProbeTimeout, data: "# piped\n"}, &stdout, &stderr, BuildInfo{}, false, fs)
	runner.stdinProbeTimeout = testProbeTimeout

	exitCode, err := runner.Run([]string{path})
	if err != nil || exitCode != 0 {
		t.Fatalf("exit=%d err=%v, want 0", exitCode, err)
	}
	if !strings.Contains(fs.fileString(path), startMarker) {
		t.Fatalf("file was not processed:\n%s", fs.fileString(path))
	}
}

// failingReader returns a non-EOF error on the first read.
type failingReader struct{}

// Read always fails with a fixed error.
func (failingReader) Read([]byte) (int, error) { return 0, errors.New("stdin broken") }

// TestStdinProbeReportsReadErrors verifies that a real read error within the
// timeout is still reported instead of being mistaken for an idle pipe.
func TestStdinProbeReportsReadErrors(t *testing.T) {
	const path = "doc.md"
	fs := newCountingFileSystem(map[string]string{path: "# T\n"})
	var stdout, stderr strings.Builder
	runner := newRunnerWithFS(failingReader{}, &stdout, &stderr, BuildInfo{}, false, fs)

	exitCode, err := runner.Run([]string{path})
	if exitCode != 1 || err == nil || !strings.Contains(err.Error(), "stdin broken") {
		t.Fatalf("exit=%d err=%v, want stdin read error", exitCode, err)
	}
	if fs.writes != 0 {
		t.Fatalf("file was written despite the stdin error")
	}
}

// TestRunnerUsesDefaultStdinProbeTimeout guards the constructor default, since
// a zero timeout would make the #55 guard miss even immediately piped input.
func TestRunnerUsesDefaultStdinProbeTimeout(t *testing.T) {
	runner := newRunnerWithFS(strings.NewReader(""), io.Discard, io.Discard, BuildInfo{}, false, newCountingFileSystem(nil))
	if runner.stdinProbeTimeout != defaultStdinProbeTimeout {
		t.Fatalf("stdinProbeTimeout = %v, want %v", runner.stdinProbeTimeout, defaultStdinProbeTimeout)
	}
}
