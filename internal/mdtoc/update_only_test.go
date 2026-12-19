package mdtoc

import (
	"os"
	"strings"
	"testing"
)

// This file covers the `--update-only` switch from issue #137. The switch lets
// hooks and editors run mdtoc over every Markdown file: documents without a
// managed container stay untouched, managed documents are regenerated from
// their persisted config, and malformed containers still fail loudly.

// updateOnlyPlainDoc is a Markdown document that never opted into mdtoc
// management. It deliberately has headings, so a regression that falls back to
// generate would visibly add a container.
const updateOnlyPlainDoc = "# Changelog\n\n## v1\n\n## v2\n"

// updateOnlyMalformedDoc contains a start marker without an end marker. It
// must never be mistaken for "no container": --update-only has to report the
// parse error instead of skipping the document silently.
const updateOnlyMalformedDoc = "# Title\n\n<!-- mdtoc -->\n\n## Intro\n"

// countingFileSystem wraps memoryFileSystem and counts writes so tests can
// prove that --update-only does not rewrite skipped files at all, not merely
// that it rewrites them with identical bytes (which would still touch mtimes
// and trigger editor reloads or file watchers).
type countingFileSystem struct {
	*memoryFileSystem
	writes int
}

// WriteFile records the write and delegates to the in-memory store.
func (fs *countingFileSystem) WriteFile(name string, data []byte, perm os.FileMode) error {
	fs.writes++
	return fs.memoryFileSystem.WriteFile(name, data, perm)
}

// newCountingFileSystem builds a write-counting virtual filesystem.
func newCountingFileSystem(files map[string]string) *countingFileSystem {
	return &countingFileSystem{memoryFileSystem: newMemoryFileSystem(files)}
}

// runUpdateOnly executes one CLI invocation against the counting filesystem.
// stdinTTY=true models a terminal without piped input; tests that pipe
// content pass the document as stdin and stdinTTY=false.
func runUpdateOnly(t *testing.T, fs *countingFileSystem, stdin string, stdinTTY bool, args ...string) (string, string, int, error) {
	t.Helper()
	var stdout, stderr strings.Builder
	runner := newRunnerWithFS(strings.NewReader(stdin), &stdout, &stderr, BuildInfo{}, stdinTTY, fs)
	exitCode, err := runner.Run(args)
	return stdout.String(), stderr.String(), exitCode, err
}

// managedFixture returns a freshly generated managed document and a stale
// variant whose ToC entry was edited by hand, so regeneration is observable.
func managedFixture(t *testing.T) (generated, stale string) {
	t.Helper()
	generated, _, err := Generate("# Title\n\n## Intro\n\n## Usage\n", DefaultOptions())
	if err != nil {
		t.Fatalf("Generate error: %v", err)
	}
	stale = strings.Replace(generated, "* [1. Intro](#intro)", "* [OUTDATED](#intro)", 1)
	if stale == generated {
		t.Fatalf("fixture did not contain the expected ToC entry:\n%s", generated)
	}
	return generated, stale
}

// TestUpdateOnlyRootSkipsFileWithoutContainer verifies the core issue #137
// promise for files across every accepted argument order and spelling: no
// container means no write, exit 0, and no output.
func TestUpdateOnlyRootSkipsFileWithoutContainer(t *testing.T) {
	const path = "CHANGELOG.md"
	variants := [][]string{
		{"--update-only", path},
		{path, "--update-only"},
		{"--update-only", "-f", path},
		{"-f", path, "--update-only"},
		{"--update-only", "--file", path},
		{"--update-only", "--file=" + path},
		{"--file=" + path, "--update-only"},
		{"--update-only", "--", path},
		{"-update-only", path},
		{path, "-update-only"},
		{"-update-only", "-f", path},
	}
	for _, args := range variants {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			fs := newCountingFileSystem(map[string]string{path: updateOnlyPlainDoc})
			stdout, stderr, exitCode, err := runUpdateOnly(t, fs, "", true, args...)
			if err != nil || exitCode != 0 {
				t.Fatalf("exit=%d err=%v, want 0 and no error", exitCode, err)
			}
			if fs.writes != 0 {
				t.Fatalf("file was written %d times, want no write", fs.writes)
			}
			if got := fs.fileString(path); got != updateOnlyPlainDoc {
				t.Fatalf("file changed:\n%s", got)
			}
			if stdout != "" || stderr != "" {
				t.Fatalf("unexpected output: stdout=%q stderr=%q", stdout, stderr)
			}
		})
	}
}

// TestUpdateOnlyRootRegeneratesManagedFile verifies that a file with a valid
// container is updated exactly like plain root mode would update it, for both
// a stale ToC and a stripped container.
func TestUpdateOnlyRootRegeneratesManagedFile(t *testing.T) {
	const path = "README.md"
	generated, stale := managedFixture(t)
	stripped, _, err := Strip(generated)
	if err != nil {
		t.Fatalf("Strip error: %v", err)
	}

	for name, input := range map[string]string{"stale": stale, "stripped": stripped} {
		for _, args := range [][]string{{"--update-only", path}, {path, "--update-only"}, {"-update-only", "-f", path}} {
			t.Run(name+" "+strings.Join(args, " "), func(t *testing.T) {
				fs := newCountingFileSystem(map[string]string{path: input})
				_, stderr, exitCode, err := runUpdateOnly(t, fs, "", true, args...)
				if err != nil || exitCode != 0 {
					t.Fatalf("exit=%d err=%v, want 0", exitCode, err)
				}
				if got := fs.fileString(path); got != generated {
					t.Fatalf("file not regenerated to the generated state:\ngot:\n%s\nwant:\n%s", got, generated)
				}
				if stderr != "" {
					t.Fatalf("unexpected stderr: %q", stderr)
				}
			})
		}
	}
}

// TestUpdateOnlyRootMatchesPlainRootForManagedFile guards against the two
// paths drifting apart: for a managed document --update-only must produce the
// same bytes as plain root mode.
func TestUpdateOnlyRootMatchesPlainRootForManagedFile(t *testing.T) {
	const path = "doc.md"
	_, stale := managedFixture(t)

	plain := newCountingFileSystem(map[string]string{path: stale})
	if _, _, exitCode, err := runUpdateOnly(t, plain, "", true, path); err != nil || exitCode != 0 {
		t.Fatalf("plain root: exit=%d err=%v", exitCode, err)
	}
	updateOnly := newCountingFileSystem(map[string]string{path: stale})
	if _, _, exitCode, err := runUpdateOnly(t, updateOnly, "", true, "--update-only", path); err != nil || exitCode != 0 {
		t.Fatalf("--update-only root: exit=%d err=%v", exitCode, err)
	}
	if plain.fileString(path) != updateOnly.fileString(path) {
		t.Fatalf("results differ:\nplain:\n%s\nupdate-only:\n%s", plain.fileString(path), updateOnly.fileString(path))
	}
}

// TestUpdateOnlyRootRejectsMalformedContainerFile verifies that markers which
// do not form a valid container produce an error and leave the file alone,
// with the same error that plain root mode reports for that input.
func TestUpdateOnlyRootRejectsMalformedContainerFile(t *testing.T) {
	const path = "doc.md"
	malformed := map[string]string{
		"missing end marker":   updateOnlyMalformedDoc,
		"duplicate start":      "<!-- mdtoc -->\n<!-- mdtoc -->\n<!-- /mdtoc -->\n\n## Intro\n",
		"end before start":     "<!-- /mdtoc -->\n<!-- mdtoc -->\n\n## Intro\n",
		"invalid config value": "<!-- mdtoc -->\n<!-- numbering=maybe -->\n<!-- /mdtoc -->\n\n## Intro\n",
	}
	for name, input := range malformed {
		t.Run(name, func(t *testing.T) {
			fs := newCountingFileSystem(map[string]string{path: input})
			_, _, exitCode, err := runUpdateOnly(t, fs, "", true, "--update-only", path)
			if exitCode != 1 || err == nil {
				t.Fatalf("exit=%d err=%v, want exit 1 with error", exitCode, err)
			}
			if fs.writes != 0 || fs.fileString(path) != input {
				t.Fatalf("malformed file was modified (writes=%d):\n%s", fs.writes, fs.fileString(path))
			}
		})
	}

	// Plain root mode dispatches malformed input to generate, which then fails
	// on the same parse error. --update-only must stay consistent with that.
	plain := newCountingFileSystem(map[string]string{path: updateOnlyMalformedDoc})
	_, _, plainExit, plainErr := runUpdateOnly(t, plain, "", true, path)
	updateOnly := newCountingFileSystem(map[string]string{path: updateOnlyMalformedDoc})
	_, _, updateExit, updateErr := runUpdateOnly(t, updateOnly, "", true, "--update-only", path)
	if plainExit != 1 || updateExit != 1 || plainErr == nil || updateErr == nil || plainErr.Error() != updateErr.Error() {
		t.Fatalf("plain root exit=%d err=%v, --update-only exit=%d err=%v; want the same error", plainExit, plainErr, updateExit, updateErr)
	}
}

// TestUpdateOnlyRootStdinPassesThroughUnchanged verifies the editor-chaining
// use case: stdin without container is echoed byte-for-byte, including CRLF
// line endings, a missing final newline, and empty input.
func TestUpdateOnlyRootStdinPassesThroughUnchanged(t *testing.T) {
	inputs := map[string]string{
		"lf":                 updateOnlyPlainDoc,
		"crlf":               "# Notes\r\n\r\n## A\r\n",
		"no trailing lf":     "# Notes\n\n## A",
		"empty":              "",
		"marker in fence":    "# Notes\n\n```md\n<!-- mdtoc -->\n```\n\n## A\n",
		"trailing blank run": "## A\n\n\n",
	}
	for name, input := range inputs {
		for _, flag := range []string{"--update-only", "-update-only"} {
			t.Run(name+" "+flag, func(t *testing.T) {
				fs := newCountingFileSystem(nil)
				stdout, stderr, exitCode, err := runUpdateOnly(t, fs, input, false, flag)
				if err != nil || exitCode != 0 {
					t.Fatalf("exit=%d err=%v, want 0", exitCode, err)
				}
				if stdout != input {
					t.Fatalf("stdout = %q, want input unchanged %q", stdout, input)
				}
				if stderr != "" {
					t.Fatalf("unexpected stderr: %q", stderr)
				}
			})
		}
	}
}

// TestUpdateOnlyRootStdinRegeneratesManagedInput verifies that piped managed
// input is regenerated to stdout like plain root mode.
func TestUpdateOnlyRootStdinRegeneratesManagedInput(t *testing.T) {
	generated, stale := managedFixture(t)
	stdout, _, exitCode, err := runUpdateOnly(t, newCountingFileSystem(nil), stale, false, "--update-only")
	if err != nil || exitCode != 0 {
		t.Fatalf("exit=%d err=%v, want 0", exitCode, err)
	}
	if stdout != generated {
		t.Fatalf("stdout not regenerated:\ngot:\n%s\nwant:\n%s", stdout, generated)
	}
}

// TestUpdateOnlyRootStdinRejectsMalformedContainer verifies that a malformed
// container on stdin fails and writes nothing to stdout, so an editor
// integration never replaces the buffer with partial output.
func TestUpdateOnlyRootStdinRejectsMalformedContainer(t *testing.T) {
	stdout, _, exitCode, err := runUpdateOnly(t, newCountingFileSystem(nil), updateOnlyMalformedDoc, false, "--update-only")
	if exitCode != 1 || err == nil {
		t.Fatalf("exit=%d err=%v, want exit 1 with error", exitCode, err)
	}
	if stdout != "" {
		t.Fatalf("stdout = %q, want empty on error", stdout)
	}
}

// TestUpdateOnlyVerboseReportsSkip verifies that the skip note is emitted only
// in verbose mode and only on stderr, for both short and long verbose flags.
func TestUpdateOnlyVerboseReportsSkip(t *testing.T) {
	for _, args := range [][]string{{"--update-only", "--verbose"}, {"-v", "--update-only"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			stdout, stderr, exitCode, err := runUpdateOnly(t, newCountingFileSystem(nil), updateOnlyPlainDoc, false, args...)
			if err != nil || exitCode != 0 {
				t.Fatalf("exit=%d err=%v, want 0", exitCode, err)
			}
			if stdout != updateOnlyPlainDoc {
				t.Fatalf("stdout = %q, want unchanged input", stdout)
			}
			if !strings.Contains(stderr, "no mdtoc container found") {
				t.Fatalf("stderr missing skip note: %q", stderr)
			}
		})
	}
}

// TestUpdateOnlyRejectsGenerateOptions verifies that --update-only conflicts
// with every generate-control flag spelling, independent of order, and that
// the conflict is reported before the file is touched.
func TestUpdateOnlyRejectsGenerateOptions(t *testing.T) {
	const path = "doc.md"
	_, stale := managedFixture(t)
	variants := [][]string{
		{"--update-only", path, "-a", "off"},
		{"-a", "off", "--update-only", path},
		{path, "--anchor=off", "--update-only"},
		{"--update-only", path, "-n", "off"},
		{"--update-only", path, "--numbering", "off"},
		{"--update-only", path, "-numbering", "off"},
		{"--update-only", path, "--toc=off"},
		{"-toc", "off", "-update-only", path},
		{"--update-only", path, "--min-level", "1"},
		{"--update-only", path, "--max-level=3"},
		{"--update-only", path, "--slug", "gitlab"},
		{"--update-only", path, "--link", "off"},
		{"--update-only", path, "-b", "-"},
		{"--update-only", path, "--bullets=+"},
	}
	for _, args := range variants {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			fs := newCountingFileSystem(map[string]string{path: stale})
			_, _, exitCode, err := runUpdateOnly(t, fs, "", true, args...)
			if exitCode != 1 || err == nil || !strings.Contains(err.Error(), "cannot be combined with generate options") {
				t.Fatalf("exit=%d err=%v, want generate-option conflict", exitCode, err)
			}
			if fs.writes != 0 {
				t.Fatalf("file was written despite the conflict")
			}
		})
	}

	// The conflict also applies to piped input.
	_, _, exitCode, err := runUpdateOnly(t, newCountingFileSystem(nil), stale, false, "--update-only", "--toc", "off")
	if exitCode != 1 || err == nil {
		t.Fatalf("stdin conflict: exit=%d err=%v, want exit 1", exitCode, err)
	}
}

// TestUpdateOnlyRejectsInlineValue verifies that `--update-only=<value>` is
// refused in root mode and in check instead of silently swallowing the file
// argument that follows it.
func TestUpdateOnlyRejectsInlineValue(t *testing.T) {
	const path = "doc.md"
	variants := [][]string{
		{"--update-only=true", path},
		{"--update-only=false", path},
		{path, "-update-only=true"},
		{"check", "--update-only=true", path},
		{"check", path, "-update-only=false"},
	}
	for _, args := range variants {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			fs := newCountingFileSystem(map[string]string{path: updateOnlyPlainDoc})
			_, _, exitCode, err := runUpdateOnly(t, fs, "", true, args...)
			if exitCode != 1 || err == nil || !strings.Contains(err.Error(), "does not take a value") {
				t.Fatalf("exit=%d err=%v, want inline-value error", exitCode, err)
			}
			if fs.writes != 0 {
				t.Fatalf("file was written despite the invalid flag form")
			}
		})
	}
}

// TestUpdateOnlyRejectedByGenerateAndStrip verifies that the switch is limited
// to root mode and check. `generate` always creates a container by contract,
// and `strip` already requires one, so the flag has no meaning there.
func TestUpdateOnlyRejectedByGenerateAndStrip(t *testing.T) {
	const path = "doc.md"
	generated, _ := managedFixture(t)
	variants := [][]string{
		{"generate", "--update-only", path},
		{"generate", path, "--update-only"},
		{"generate", "-update-only", "-f", path},
		{"strip", "--update-only", path},
		{"strip", path, "--update-only"},
		{"strip", "--raw", "-update-only", "-f", path},
	}
	for _, args := range variants {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			fs := newCountingFileSystem(map[string]string{path: generated})
			_, _, exitCode, err := runUpdateOnly(t, fs, "", true, args...)
			if exitCode != 1 || err == nil || !strings.Contains(err.Error(), "update-only") {
				t.Fatalf("exit=%d err=%v, want undefined-flag error", exitCode, err)
			}
			if fs.writes != 0 {
				t.Fatalf("file was written despite the rejected flag")
			}
		})
	}
}

// TestUpdateOnlyCheckFile verifies `check --update-only` for every container
// state and the accepted argument orders and spellings.
func TestUpdateOnlyCheckFile(t *testing.T) {
	const path = "doc.md"
	generated, stale := managedFixture(t)
	cases := []struct {
		name     string
		input    string
		wantExit int
	}{
		{name: "no container passes", input: updateOnlyPlainDoc, wantExit: 0},
		{name: "up to date passes", input: generated, wantExit: 0},
		{name: "stale fails", input: stale, wantExit: 2},
		{name: "malformed errors", input: updateOnlyMalformedDoc, wantExit: 1},
	}
	orders := [][]string{
		{"check", "--update-only", path},
		{"check", path, "--update-only"},
		{"check", "-f", path, "--update-only"},
		{"check", "--update-only", "--file=" + path},
		{"check", "-update-only", path},
		{"check", "--update-only", "-v", path},
	}
	for _, tc := range cases {
		for _, args := range orders {
			t.Run(tc.name+" "+strings.Join(args, " "), func(t *testing.T) {
				fs := newCountingFileSystem(map[string]string{path: tc.input})
				_, _, exitCode, err := runUpdateOnly(t, fs, "", true, args...)
				if exitCode != tc.wantExit {
					t.Fatalf("exit=%d err=%v, want %d", exitCode, err, tc.wantExit)
				}
				if (tc.wantExit == 0) != (err == nil) {
					t.Fatalf("exit=%d but err=%v", exitCode, err)
				}
				if fs.writes != 0 {
					t.Fatalf("check wrote the file")
				}
			})
		}
	}
}

// TestUpdateOnlyCheckStdin verifies `check --update-only` on piped input and
// that check never echoes the document to stdout.
func TestUpdateOnlyCheckStdin(t *testing.T) {
	generated, stale := managedFixture(t)
	for input, wantExit := range map[string]int{updateOnlyPlainDoc: 0, generated: 0, stale: 2, updateOnlyMalformedDoc: 1} {
		stdout, _, exitCode, err := runUpdateOnly(t, newCountingFileSystem(nil), input, false, "check", "--update-only")
		if exitCode != wantExit {
			t.Fatalf("input %q: exit=%d err=%v, want %d", input, exitCode, err, wantExit)
		}
		if stdout != "" {
			t.Fatalf("check wrote to stdout: %q", stdout)
		}
	}
}

// TestCheckWithoutUpdateOnlyStillRequiresContainer pins the unchanged default:
// without the switch, check keeps failing for documents without container.
func TestCheckWithoutUpdateOnlyStillRequiresContainer(t *testing.T) {
	const path = "doc.md"
	fs := newCountingFileSystem(map[string]string{path: updateOnlyPlainDoc})
	_, _, exitCode, err := runUpdateOnly(t, fs, "", true, "check", path)
	if exitCode != 1 || err == nil || !strings.Contains(err.Error(), "requires a valid mdtoc container") {
		t.Fatalf("exit=%d err=%v, want container-required error", exitCode, err)
	}
}

// TestUpdateOnlyHelpAndVersionStillWork verifies that informational flags keep
// precedence, so `--update-only` can sit in shell aliases without breaking
// `--help` or `--version`.
func TestUpdateOnlyHelpAndVersionStillWork(t *testing.T) {
	cases := []struct {
		args []string
		want string
	}{
		{args: []string{"--update-only", "--help"}, want: "Usage:"},
		{args: []string{"--help", "--verbose", "-update-only"}, want: "--update-only"},
		{args: []string{"--update-only", "--version"}, want: "mdtoc dev"},
		{args: []string{"check", "--update-only", "--help"}, want: "--update-only"},
		{args: []string{"check", "--help", "--verbose"}, want: "passes unchecked"},
	}
	for _, tc := range cases {
		t.Run(strings.Join(tc.args, " "), func(t *testing.T) {
			stdout, _, exitCode, err := runUpdateOnly(t, newCountingFileSystem(nil), "", true, tc.args...)
			if err != nil || exitCode != 0 {
				t.Fatalf("exit=%d err=%v, want 0", exitCode, err)
			}
			if !strings.Contains(stdout, tc.want) {
				t.Fatalf("stdout missing %q:\n%s", tc.want, stdout)
			}
		})
	}
}

// TestUpdateOnlyInteractiveWithoutInputShowsHelp verifies that the switch
// alone on a terminal behaves like a bare `mdtoc` call instead of waiting for
// input or reporting an error.
func TestUpdateOnlyInteractiveWithoutInputShowsHelp(t *testing.T) {
	stdout, _, exitCode, err := runUpdateOnly(t, newCountingFileSystem(nil), "", true, "--update-only")
	if err != nil || exitCode != 0 {
		t.Fatalf("exit=%d err=%v, want 0", exitCode, err)
	}
	if !strings.Contains(stdout, "Usage:") {
		t.Fatalf("stdout missing help:\n%s", stdout)
	}
}

// TestUpdateOnlyRejectsMixedFileAndStdin verifies that the existing
// single-input-source rule still applies with the switch.
func TestUpdateOnlyRejectsMixedFileAndStdin(t *testing.T) {
	const path = "doc.md"
	fs := newCountingFileSystem(map[string]string{path: updateOnlyPlainDoc})
	_, _, exitCode, err := runUpdateOnly(t, fs, updateOnlyPlainDoc, false, "--update-only", path)
	if exitCode != 1 || err == nil || !strings.Contains(err.Error(), "exactly one input source") {
		t.Fatalf("exit=%d err=%v, want input-source conflict", exitCode, err)
	}
}
