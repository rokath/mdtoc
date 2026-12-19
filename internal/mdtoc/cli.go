package mdtoc

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// fileSystem abstracts CLI file access so workflow tests can validate the
// command behavior without touching the host filesystem.
type fileSystem interface {
	ReadFile(name string) ([]byte, error)
	WriteFile(name string, data []byte, perm os.FileMode) error
}

// osFileSystem implements fileSystem on top of the local OS filesystem.
type osFileSystem struct{}

// ReadFile loads a file from the local filesystem.
func (osFileSystem) ReadFile(name string) ([]byte, error) {
	return os.ReadFile(name)
}

// WriteFile persists a file on the local filesystem.
func (osFileSystem) WriteFile(name string, data []byte, perm os.FileMode) error {
	return os.WriteFile(name, data, perm)
}

// BuildInfo contains release metadata injected by the build system.
type BuildInfo struct {
	Version string
	Commit  string
	Date    string
}

// normalized returns a fully populated build-info struct so the CLI never has
// to special-case unset goreleaser metadata.
func (b BuildInfo) normalized() BuildInfo {
	if b.Version == "" {
		b.Version = "dev"
	}
	if b.Commit == "" {
		b.Commit = "unknown"
	}
	if b.Date == "" {
		b.Date = "unknown"
	}
	return b
}

// generateInvocation captures one normalized `generate` command request after
// CLI parsing but before document execution.
type generateInvocation struct {
	input       inputSource
	options     Options
	verbose     bool
	help        bool
	verboseOnly bool
}

// simpleInvocation captures one normalized `check` request.
type simpleInvocation struct {
	input       inputSource
	verbose     bool
	help        bool
	verboseOnly bool
	// updateOnly makes `check` succeed without comparing anything when the
	// document has no managed container (issue #137). It is only set for
	// commands whose argument spec accepts `--update-only`.
	updateOnly bool
}

// stripInvocation captures one normalized `strip` request, including the
// command-specific `--raw` switch.
type stripInvocation struct {
	input       inputSource
	raw         bool
	verbose     bool
	help        bool
	verboseOnly bool
}

// rootInvocation captures the richer root-command mode, where help/version and
// smart root-command dispatch coexist.
type rootInvocation struct {
	input             inputSource
	options           Options
	verbose           bool
	help              bool
	showVersion       bool
	verboseOnly       bool
	generateOverrides bool
	// updateOnly restricts root mode to documents that already contain a
	// managed container (issue #137): such documents are regenerated from their
	// persisted config, all others are passed through unchanged.
	updateOnly bool
}

// defaultStdinProbeTimeout bounds how long file-backed commands wait for the
// first byte of non-interactive stdin while checking for mixed input (#55).
// An open pipe that never receives data must not block the CLI (#138). Writers
// such as `cat file | mdtoc file` deliver their first byte within a few
// milliseconds, so 100 ms keeps the guard effective without a noticeable delay
// for idle pipes left open by editors, hooks, or process spawners.
const defaultStdinProbeTimeout = 100 * time.Millisecond

// Runner owns the CLI streams and the input metadata needed to distinguish
// interactive terminal use from piped stdin use.
type Runner struct {
	stdin     io.Reader
	stdout    io.Writer
	stderr    io.Writer
	buildInfo BuildInfo
	stdinTTY  bool
	fs        fileSystem
	// stdinPeek preserves probed stdin bytes so a later stdin read sees the full stream.
	stdinPeek []byte
	// stdinSeen reports whether stdinHasContent already probed the stream state.
	stdinSeen bool
	// stdinProbeTimeout limits the mixed-input probe; see
	// defaultStdinProbeTimeout. Tests shorten it to keep idle-pipe cases fast.
	stdinProbeTimeout time.Duration
}

// NewRunner creates a testable CLI runner with default build metadata.
func NewRunner(stdin io.Reader, stdout, stderr io.Writer) *Runner {
	return NewRunnerWithBuildInfo(stdin, stdout, stderr, BuildInfo{})
}

// NewRunnerWithBuildInfo creates a testable CLI runner with injected build metadata.
func NewRunnerWithBuildInfo(stdin io.Reader, stdout, stderr io.Writer, buildInfo BuildInfo) *Runner {
	return newRunner(stdin, stdout, stderr, buildInfo, isInteractiveInput(stdin))
}

// newRunner builds a runner with explicitly injected stdin interactivity. Tests
// use this to model terminal invocations without touching real file
// descriptors.
func newRunner(stdin io.Reader, stdout, stderr io.Writer, buildInfo BuildInfo, stdinTTY bool) *Runner {
	return newRunnerWithFS(stdin, stdout, stderr, buildInfo, stdinTTY, osFileSystem{})
}

// newRunnerWithFS injects both stdin metadata and a mockable filesystem.
func newRunnerWithFS(stdin io.Reader, stdout, stderr io.Writer, buildInfo BuildInfo, stdinTTY bool, fs fileSystem) *Runner {
	return &Runner{
		stdin:     stdin,
		stdout:    stdout,
		stderr:    stderr,
		buildInfo: buildInfo.normalized(),
		stdinTTY:  stdinTTY,
		fs:        fs,

		stdinProbeTimeout: defaultStdinProbeTimeout,
	}
}

// Run executes the CLI and returns the process exit code that main should use.
func (r *Runner) Run(args []string) (int, error) {
	if len(args) == 0 {
		if r.stdinTTY {
			fmt.Fprint(r.stdout, shortHelp())
			return 0, nil
		}
		return r.runRoot(args)
	}
	if isRemovedSubcommand(args[0]) {
		return 1, removedSubcommandError(args[0])
	}
	if !isSubcommand(args[0]) {
		return r.runRoot(args)
	}
	switch args[0] {
	case "generate":
		return r.runGenerate(args[1:])
	case "strip":
		return r.runStrip(args[1:])
	case "check":
		return r.runCheck(args[1:])
	default:
		return 1, fmt.Errorf("unknown command %q", args[0])
	}
}

// runRoot handles help/version requests and the root convenience mode that
// creates or updates managed documents without an explicit subcommand.
func (r *Runner) runRoot(args []string) (int, error) {
	inv, err := parseRootInvocation(args)
	if err != nil {
		return 1, err
	}
	if inv.help {
		if inv.verbose {
			fmt.Fprint(r.stdout, longHelp())
		} else {
			fmt.Fprint(r.stdout, shortHelp())
		}
		return 0, nil
	}
	if inv.showVersion {
		r.writeVersion(inv.verbose)
		return 0, nil
	}
	// Generate options ask for a fresh container layout, while --update-only
	// promises never to create one. Accepting both would make the result depend
	// on whether the document happens to contain a container, so the
	// combination is rejected before any input is read.
	if inv.updateOnly && inv.generateOverrides {
		return 1, errors.New("--update-only cannot be combined with generate options; edit the container config or run `mdtoc generate` instead")
	}
	source, err := r.resolveRequestedInput(inv.input)
	if err != nil {
		return 1, err
	}
	if source.kind == inputSourceNone {
		if inv.verboseOnly {
			fmt.Fprint(r.stdout, longHelp())
			return 0, nil
		}
		fmt.Fprint(r.stdout, shortHelp())
		return 0, nil
	}

	input, err := r.readInput(source)
	if err != nil {
		return 1, err
	}
	if inv.updateOnly {
		return r.executeUpdateOnly(source, input, inv.verbose)
	}
	if shouldUseGenerateInRootMode(input, inv.generateOverrides) {
		return r.executeGenerate(source, input, inv.options, inv.verbose)
	}
	return r.executeRegen(source, input, inv.verbose)
}

// runGenerate parses and executes the explicit `generate` subcommand.
func (r *Runner) runGenerate(args []string) (int, error) {
	inv, err := parseGenerateInvocation(args)
	if err != nil {
		return 1, err
	}
	if inv.help {
		fmt.Fprint(r.stdout, generateHelp(inv.verbose))
		return 0, nil
	}
	source, err := r.resolveRequestedInput(inv.input)
	if err != nil {
		return 1, err
	}
	if source.kind == inputSourceNone {
		if inv.verboseOnly {
			fmt.Fprint(r.stdout, generateHelp(true))
			return 0, nil
		}
		return 1, r.missingInputError()
	}

	input, err := r.readInput(source)
	if err != nil {
		return 1, err
	}
	return r.executeGenerate(source, input, inv.options, inv.verbose)
}

// runStrip parses and executes the explicit `strip` subcommand.
func (r *Runner) runStrip(args []string) (int, error) {
	inv, err := parseStripInvocation(args)
	if err != nil {
		return 1, err
	}
	if inv.help {
		fmt.Fprint(r.stdout, stripHelp(inv.verbose))
		return 0, nil
	}
	source, err := r.resolveRequestedInput(inv.input)
	if err != nil {
		return 1, err
	}
	if source.kind == inputSourceNone {
		if inv.verboseOnly {
			fmt.Fprint(r.stdout, stripHelp(true))
			return 0, nil
		}
		return 1, r.missingInputError()
	}

	input, err := r.readInput(source)
	if err != nil {
		return 1, err
	}
	return r.executeStrip(source, input, inv.raw, inv.verbose)
}

// runCheck parses and executes the explicit `check` subcommand.
func (r *Runner) runCheck(args []string) (int, error) {
	inv, err := parseCheckInvocation(args)
	if err != nil {
		return 1, err
	}
	if inv.help {
		fmt.Fprint(r.stdout, checkHelp(inv.verbose))
		return 0, nil
	}
	source, err := r.resolveRequestedInput(inv.input)
	if err != nil {
		return 1, err
	}
	if source.kind == inputSourceNone {
		if inv.verboseOnly {
			fmt.Fprint(r.stdout, checkHelp(true))
			return 0, nil
		}
		return 1, r.missingInputError()
	}

	input, err := r.readInput(source)
	if err != nil {
		return 1, err
	}
	return r.executeCheck(input, inv.verbose, inv.updateOnly)
}

// parseRootInvocation parses the top-level invocation. It intentionally accepts
// both file selection and generate control flags because root mode may need to
// dispatch to either a fresh generate path or the persisted-config restore path.
func parseRootInvocation(args []string) (rootInvocation, error) {
	normalized, err := normalizeCLIArgs(args, rootCommandArgSpec())
	if err != nil {
		return rootInvocation{}, err
	}

	fs := flag.NewFlagSet("mdtoc", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	numbering := fs.String("numbering", "on", "")
	numberingShort := fs.String("n", "", "")
	minLevel := fs.Int("min-level", 2, "")
	maxLevel := fs.Int("max-level", 4, "")
	anchor := fs.String("anchor", "on", "")
	anchorShort := fs.String("a", "", "")
	slug := fs.String("slug", string(SlugGitHub), "")
	link := fs.String("link", "on", "")
	toc := fs.String("toc", "on", "")
	bullets := fs.String("bullets", "auto", "")
	bulletsShort := fs.String("b", "", "")
	help := fs.Bool("help", false, "")
	helpShort := fs.Bool("h", false, "")
	showVersion := fs.Bool("version", false, "")
	verbose := fs.Bool("verbose", false, "")
	verboseShort := fs.Bool("v", false, "")
	updateOnly := fs.Bool("update-only", false, "")
	if err := fs.Parse(normalized.parseArgs); err != nil {
		return rootInvocation{}, enhanceFlagParseError(err)
	}

	if *verboseShort {
		*verbose = true
	}
	if *helpShort {
		*help = true
	}
	if *numberingShort != "" {
		*numbering = *numberingShort
	}
	if *anchorShort != "" {
		*anchor = *anchorShort
	}
	if *bulletsShort != "" {
		*bullets = *bulletsShort
	}

	options, err := buildGenerateOptions(*numbering, *minLevel, *maxLevel, *slug, *anchor, *link, *toc, *bullets)
	if err != nil {
		return rootInvocation{}, err
	}
	return rootInvocation{
		input:             normalized.input,
		options:           options,
		verbose:           *verbose,
		help:              *help,
		showVersion:       *showVersion,
		verboseOnly:       isVerboseOnlyInvocation(normalized.parseArgs),
		generateOverrides: hasExplicitGenerateControlFlag(normalized.parseArgs),
		updateOnly:        *updateOnly,
	}, nil
}

// parseGenerateInvocation parses the explicit `generate` subcommand after
// positional files and `--file` were normalized into a single input source.
func parseGenerateInvocation(args []string) (generateInvocation, error) {
	normalized, err := normalizeCLIArgs(args, generateCommandArgSpec())
	if err != nil {
		return generateInvocation{}, err
	}

	fs := flag.NewFlagSet("generate", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	numbering := fs.String("numbering", "on", "")
	numberingShort := fs.String("n", "", "")
	minLevel := fs.Int("min-level", 2, "")
	maxLevel := fs.Int("max-level", 4, "")
	anchor := fs.String("anchor", "on", "")
	anchorShort := fs.String("a", "", "")
	slug := fs.String("slug", string(SlugGitHub), "")
	link := fs.String("link", "on", "")
	toc := fs.String("toc", "on", "")
	bullets := fs.String("bullets", "auto", "")
	bulletsShort := fs.String("b", "", "")
	verbose := fs.Bool("verbose", false, "")
	verboseShort := fs.Bool("v", false, "")
	help := fs.Bool("help", false, "")
	helpShort := fs.Bool("h", false, "")
	if err := fs.Parse(normalized.parseArgs); err != nil {
		return generateInvocation{}, enhanceFlagParseError(err)
	}

	if *verboseShort {
		*verbose = true
	}
	if *helpShort {
		*help = true
	}
	if *numberingShort != "" {
		*numbering = *numberingShort
	}
	if *anchorShort != "" {
		*anchor = *anchorShort
	}
	if *bulletsShort != "" {
		*bullets = *bulletsShort
	}

	options, err := buildGenerateOptions(*numbering, *minLevel, *maxLevel, *slug, *anchor, *link, *toc, *bullets)
	if err != nil {
		return generateInvocation{}, err
	}
	return generateInvocation{
		input:       normalized.input,
		options:     options,
		verbose:     *verbose,
		help:        *help,
		verboseOnly: isVerboseOnlyInvocation(normalized.parseArgs),
	}, nil
}

// parseCheckInvocation parses the explicit `check` subcommand.
func parseCheckInvocation(args []string) (simpleInvocation, error) {
	return parseSimpleInvocation("check", args, checkCommandArgSpec())
}

// parseSimpleInvocation parses a subcommand that only accepts help, verbose,
// and an input source.
func parseSimpleInvocation(name string, args []string, spec argumentSpec) (simpleInvocation, error) {
	normalized, err := normalizeCLIArgs(args, spec)
	if err != nil {
		return simpleInvocation{}, err
	}

	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	verbose := fs.Bool("verbose", false, "")
	verboseShort := fs.Bool("v", false, "")
	help := fs.Bool("help", false, "")
	helpShort := fs.Bool("h", false, "")
	// Register --update-only only for commands whose spec accepts it, so any
	// other simple command keeps rejecting it as an undefined flag.
	updateOnly := new(bool)
	if spec.boolFlags["--update-only"] {
		updateOnly = fs.Bool("update-only", false, "")
	}
	if err := fs.Parse(normalized.parseArgs); err != nil {
		return simpleInvocation{}, enhanceFlagParseError(err)
	}

	if *verboseShort {
		*verbose = true
	}
	if *helpShort {
		*help = true
	}
	return simpleInvocation{
		input:       normalized.input,
		verbose:     *verbose,
		help:        *help,
		verboseOnly: isVerboseOnlyInvocation(normalized.parseArgs),
		updateOnly:  *updateOnly,
	}, nil
}

// parseStripInvocation parses the explicit `strip` subcommand.
func parseStripInvocation(args []string) (stripInvocation, error) {
	normalized, err := normalizeCLIArgs(args, stripCommandArgSpec())
	if err != nil {
		return stripInvocation{}, err
	}

	fs := flag.NewFlagSet("strip", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	raw := fs.Bool("raw", false, "")
	verbose := fs.Bool("verbose", false, "")
	verboseShort := fs.Bool("v", false, "")
	help := fs.Bool("help", false, "")
	helpShort := fs.Bool("h", false, "")
	if err := fs.Parse(normalized.parseArgs); err != nil {
		return stripInvocation{}, enhanceFlagParseError(err)
	}

	if *verboseShort {
		*verbose = true
	}
	if *helpShort {
		*help = true
	}
	return stripInvocation{
		input:       normalized.input,
		raw:         *raw,
		verbose:     *verbose,
		help:        *help,
		verboseOnly: isVerboseOnlyInvocation(normalized.parseArgs),
	}, nil
}

// buildGenerateOptions converts the CLI flag strings into the validated
// execution options consumed by Generate.
func buildGenerateOptions(numbering string, minLevel, maxLevel int, slug string, anchor string, link string, toc string, bullets string) (Options, error) {
	numberingValue, err := parseBoolValue(numbering)
	if err != nil {
		return Options{}, err
	}
	slugValue, err := parseSlugMode(slug)
	if err != nil {
		return Options{}, err
	}
	anchorValue, err := parseBoolValue(anchor)
	if err != nil {
		return Options{}, err
	}
	linkValue, err := parseBoolValue(link)
	if err != nil {
		return Options{}, err
	}
	tocValue, err := parseBoolValue(toc)
	if err != nil {
		return Options{}, err
	}
	bulletValue, err := parseBulletMode(bullets)
	if err != nil {
		return Options{}, err
	}
	return Options{
		Numbering: numberingValue,
		MinLevel:  minLevel,
		MaxLevel:  maxLevel,
		Slug:      slugValue,
		Anchor:    anchorValue,
		AnchorSet: true,
		Link:      linkValue,
		LinkSet:   true,
		TOC:       tocValue,
		Bullets:   bulletValue,
	}, nil
}

// resolveRequestedInput finalizes the input source after argv parsing by
// combining the requested file/none state with knowledge about whether stdin is
// interactive.
func (r *Runner) resolveRequestedInput(requested inputSource) (inputSource, error) {
	if requested.kind == inputSourceFile {
		if !r.stdinTTY {
			hasContent, err := r.stdinHasContent()
			if err != nil {
				return inputSource{}, err
			}
			if hasContent {
				if requested.viaFlag {
					return inputSource{}, errors.New("cannot use --file together with piped stdin")
				}
				return inputSource{}, errors.New("provide exactly one input source: positional file, --file, or stdin")
			}
		}
		return requested, nil
	}
	if !r.stdinTTY {
		return inputSource{kind: inputSourceStdin}, nil
	}
	return inputSource{kind: inputSourceNone}, nil
}

// missingInputError reports the user-facing guidance when a command that needs
// document input was invoked interactively without a file and without piped stdin.
func (r *Runner) missingInputError() error {
	return errors.New("no input provided; use --file <name>, a positional file, or pipe Markdown via stdin")
}

// shouldUseGenerateInRootMode applies the issue #53 dispatch rule. Explicit
// generate-shaping flags always force `generate`; otherwise only a valid managed
// an existing valid container selects the persisted-config regeneration path.
func shouldUseGenerateInRootMode(input string, generateOverrides bool) bool {
	if generateOverrides {
		return true
	}
	parsed, err := ParseDocument(input)
	return err != nil || parsed.Container == nil
}

// executeGenerate runs the already-decided generate workflow against document
// text that was read by the caller from the resolved input source.
func (r *Runner) executeGenerate(source inputSource, input string, opts Options, verbose bool) (int, error) {
	result, warnings, err := Generate(input, opts)
	if err != nil {
		return 1, err
	}
	if err := r.writeOutput(source, result); err != nil {
		return 1, err
	}
	r.writeDiagnostics(verbose, warnings)
	return 0, nil
}

// executeRegen runs the already-decided persisted-config restore workflow against document text
// that was read by the caller from the resolved input source.
func (r *Runner) executeRegen(source inputSource, input string, verbose bool) (int, error) {
	result, warnings, err := Regen(input)
	if err != nil {
		return 1, err
	}
	if err := r.writeOutput(source, result); err != nil {
		return 1, err
	}
	r.writeDiagnostics(verbose, warnings)
	return 0, nil
}

// updateOnlySkipNote is the verbose-mode diagnostic emitted when --update-only
// leaves a document untouched because it has no managed container. It goes to
// stderr only, so piped stdout stays byte-identical to the input.
const updateOnlySkipNote = "info: no mdtoc container found; document left unchanged (--update-only)"

// executeUpdateOnly implements root mode with --update-only (issue #137).
//
// Three cases are distinguished on purpose:
//   - no container markers at all: the document never opted into mdtoc, so it
//     is left alone. A file is not rewritten; stdin is copied to stdout
//     byte-for-byte (no line-ending normalization), so editors can chain mdtoc
//     with other formatters.
//   - a valid container: regenerate from the persisted config, exactly like
//     plain root mode does.
//   - a malformed container: report the parse error instead of silently
//     skipping. The markers show the document is meant to be managed. This
//     matches plain root mode, whose generate fallback fails on the same
//     parse error.
func (r *Runner) executeUpdateOnly(source inputSource, input string, verbose bool) (int, error) {
	parsed, err := ParseDocument(input)
	if err != nil {
		return 1, err
	}
	if parsed.Container == nil {
		if source.kind != inputSourceFile {
			if _, err := io.WriteString(r.stdout, input); err != nil {
				return 1, err
			}
		}
		r.writeDiagnostics(verbose, []string{updateOnlySkipNote})
		return 0, nil
	}
	return r.executeRegen(source, input, verbose)
}

// executeStrip runs the already-decided strip workflow against document text
// that was read by the caller from the resolved input source.
func (r *Runner) executeStrip(source inputSource, input string, raw bool, verbose bool) (int, error) {
	var (
		result   string
		warnings []string
		err      error
	)
	if raw {
		result, warnings, err = StripRaw(input)
	} else {
		result, warnings, err = Strip(input)
	}
	if err != nil {
		return 1, err
	}
	if err := r.writeOutput(source, result); err != nil {
		return 1, err
	}
	r.writeDiagnostics(verbose, warnings)
	return 0, nil
}

// executeCheck runs the check workflow. Unlike the mutating commands it never
// writes document content back, but it still emits warnings in verbose mode.
//
// With updateOnly (issue #137) a document without any container markers counts
// as success, so hooks can run `check --update-only` over all Markdown files.
// Malformed containers still fail, because they indicate intended management.
func (r *Runner) executeCheck(input string, verbose bool, updateOnly bool) (int, error) {
	if updateOnly {
		parsed, err := ParseDocument(input)
		if err != nil {
			return 1, err
		}
		if parsed.Container == nil {
			r.writeDiagnostics(verbose, []string{updateOnlySkipNote})
			return 0, nil
		}
	}
	ok, warnings, err := Check(input)
	if err != nil {
		return 1, err
	}
	r.writeDiagnostics(verbose, warnings)
	if ok {
		return 0, nil
	}
	return 2, errors.New("document does not match the reconstructed target state")
}

// readInput loads the document from the already-resolved input source.
func (r *Runner) readInput(source inputSource) (string, error) {
	if source.kind == inputSourceFile {
		b, err := r.fs.ReadFile(source.file)
		return string(b), err
	}
	reader := r.stdin
	if len(r.stdinPeek) > 0 {
		reader = io.MultiReader(bytes.NewReader(r.stdinPeek), r.stdin)
		r.stdinPeek = nil
	}
	b, err := io.ReadAll(reader)
	return string(b), err
}

// stdinProbeResult carries the outcome of one probe read from the reader
// goroutine back to stdinHasContent.
type stdinProbeResult struct {
	data []byte
	err  error
}

// stdinHasContent probes one byte from non-interactive stdin so file-backed
// commands can distinguish actual mixed input from CI environments where stdin
// is merely redirected and already at EOF.
//
// The read runs in a goroutine and is bounded by stdinProbeTimeout (#138): a
// pipe that stays open without data would otherwise block forever. A timeout
// counts as "no stdin content", so the explicitly selected file is processed.
// Only this function touches the Runner fields; the goroutine reports through a
// buffered channel, so a late read after a timeout cannot race with them and
// the goroutine can always finish. A byte that arrives after the timeout is
// dropped deliberately: file-backed commands never read stdin afterwards.
func (r *Runner) stdinHasContent() (bool, error) {
	if r.stdinTTY {
		return false, nil
	}
	if r.stdinSeen {
		return len(r.stdinPeek) > 0, nil
	}
	r.stdinSeen = true

	results := make(chan stdinProbeResult, 1)
	go func(reader io.Reader) {
		var probe [1]byte
		n, err := reader.Read(probe[:])
		results <- stdinProbeResult{data: append([]byte(nil), probe[:n]...), err: err}
	}(r.stdin)

	timer := time.NewTimer(r.stdinProbeTimeout)
	defer timer.Stop()

	select {
	case result := <-results:
		if len(result.data) > 0 {
			r.stdinPeek = append(r.stdinPeek[:0], result.data...)
			return true, nil
		}
		if result.err == nil || errors.Is(result.err, io.EOF) {
			return false, nil
		}
		return false, result.err
	case <-timer.C:
		return false, nil
	}
}

// writeOutput routes the transformed content back to the matching destination
// for the resolved input source.
func (r *Runner) writeOutput(source inputSource, content string) error {
	if source.kind == inputSourceFile {
		return r.fs.WriteFile(source.file, []byte(content), 0o644)
	}
	_, err := io.WriteString(r.stdout, content)
	return err
}

// writeDiagnostics emits collected warnings only in verbose mode.
func (r *Runner) writeDiagnostics(verbose bool, warnings []string) {
	if !verbose {
		return
	}
	for _, warning := range warnings {
		fmt.Fprintln(r.stderr, warning)
	}
}

// writeVersion renders the short or verbose version output.
func (r *Runner) writeVersion(verbose bool) {
	if verbose {
		fmt.Fprintf(r.stdout, "mdtoc %s\ncommit: %s\ndate: %s\nGo-based Markdown ToC manager\n", r.buildInfo.Version, r.buildInfo.Commit, r.buildInfo.Date)
		return
	}
	fmt.Fprintf(r.stdout, "mdtoc %s\ncommit: %s\ndate: %s\n", r.buildInfo.Version, r.buildInfo.Commit, r.buildInfo.Date)
}

// isSubcommand reports whether the first CLI token names a supported explicit
// subcommand. Everything else is now handled by root convenience mode.
func isSubcommand(arg string) bool {
	switch arg {
	case "generate", "strip", "check":
		return true
	default:
		return false
	}
}

func isRemovedSubcommand(arg string) bool {
	switch arg {
	case "regen", "refresh":
		return true
	default:
		return false
	}
}

// isInteractiveInput reports whether the reader is backed by a terminal device.
func isInteractiveInput(r io.Reader) bool {
	f, ok := r.(*os.File)
	if !ok {
		return false
	}
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

// shortHelp returns the compact root help text.
func shortHelp() string {
	return strings.TrimSpace(`Usage: mdtoc <command>
       mdtoc [--file <name> | <name>] [--update-only | GENERATE OPTIONS]
       mdtoc [--update-only | GENERATE OPTIONS] < INPUT.md

Commands:
  generate [--file <name> | <name>] [--verbose] [OPTIONS]  generate or update ToC, numbers, and anchors
  check    [--file <name> | <name>] [--verbose]            validate that the document matches regenerated output
  strip    [--file <name> | <name>] [--verbose] [--raw]    remove managed artifacts and keep the container

Details: mdtoc -v   short for mdtoc --help --verbose
`) + "\n"
}

// longHelp returns the root help text with the command summary section.
func longHelp() string {
	return strings.TrimSpace(`mdtoc - deterministic Markdown ToC manager

Usage: mdtoc <command>
       mdtoc [--file <name> | <name>] [--update-only | GENERATE OPTIONS]
       mdtoc [--update-only | GENERATE OPTIONS] < INPUT.md

Without a subcommand, mdtoc updates an existing managed container or creates a
new one when none exists. Explicit generate options still override persisted
container settings. With --update-only, documents without a container are left
unchanged (stdin is copied to stdout) and check succeeds for them.

Commands:
  generate [--file <name> | <name>] [--verbose] [OPTIONS]  generate or update ToC, numbers, and anchors
  check    [--file <name> | <name>] [--verbose]            validate that the document matches regenerated output
  strip    [--file <name> | <name>] [--verbose] [--raw]    remove managed artifacts and keep the container

Generate options:
  --numbering=on  heading numbers on or off
  --min-level=2   minimum heading level (valid 1 to --max-level)
  --max-level=4   maximum heading level (valid --min-level to 6)
  --slug=github   slug profile: github, gitlab, or crossnote
  --anchor=on     inline anchors on or off
  --link=on       ToC entries as links on or off
  --toc=on        table of contents on or off
  --bullets=auto  ToC bullets auto, *, -, or +

Root and check option:
  --update-only   skip documents without mdtoc container; cannot be combined
                  with generate options

Help:
  mdtoc [--help] [--verbose]         general help
  mdtoc <command> --help [--verbose] specific help
  mdtoc --version [--verbose]        version info

Info: https://github.com/rokath/mdtoc/
`) + "\n"
}

// generateHelp returns the generate subcommand help text.
func generateHelp(verbose bool) string {
	if verbose {
		return strings.TrimSpace(`mdtoc generate [--file <name> | <name>] [--verbose] [OPTIONS]

Generate or update ToC, heading numbers, and anchors.

Options:
  --numbering, -n <on|off>
  --min-level <N>
  --max-level <N>
  --slug <github|gitlab|crossnote>
  --anchor, -a <on|off|true|false>
  --link <on|off|true|false>
  --toc <on|off>
  --bullets, -b <auto|*|-|+>
  --file, -f <name>
  --verbose, -v
  --help, -h
`) + "\n"
	}
	return strings.TrimSpace(`mdtoc generate [--file <name> | <name>] [--verbose] [OPTIONS]

Options:
  --numbering, -n <on|off>
  --min-level <N>
  --max-level <N>
  --slug <github|gitlab|crossnote>
  --anchor, -a <on|off|true|false>
  --link <on|off|true|false>
  --toc <on|off>
  --bullets, -b <auto|*|-|+>
  --file, -f <name>
  --verbose, -v
  --help, -h
`) + "\n"
}

// stripHelp returns the strip subcommand help text.
func stripHelp(verbose bool) string {
	if verbose {
		return strings.TrimSpace(`mdtoc strip [--file <name> | <name>] [--verbose] [--raw]

Remove managed artifacts and optionally the entire managed container.

Options:
  --raw
  --file, -f <name>
  --verbose, -v
  --help, -h
`) + "\n"
	}
	return strings.TrimSpace(`mdtoc strip [--file <name> | <name>] [--verbose] [--raw]

Options:
  --raw
  --file, -f <name>
  --verbose, -v
  --help, -h
`) + "\n"
}

// checkHelp returns the check subcommand help text.
func checkHelp(verbose bool) string {
	if verbose {
		return strings.TrimSpace(`mdtoc check [--file <name> | <name>] [--verbose] [--update-only]

Reconstruct the generated target output and compare it byte-for-byte.
With --update-only, a document without mdtoc container passes unchecked.

Options:
  --update-only
  --file, -f <name>
  --verbose, -v
  --help, -h
`) + "\n"
	}
	return strings.TrimSpace(`mdtoc check [--file <name> | <name>] [--verbose] [--update-only]

Options:
  --update-only
  --file, -f <name>
  --verbose, -v
	--help, -h
`) + "\n"
}

// enhanceFlagParseError adds a focused hint when a known subcommand was passed
// in flag position such as `--refresh` instead of a supported subcommand.
func enhanceFlagParseError(err error) error {
	msg := err.Error()
	const prefix = "flag provided but not defined: "
	if !strings.HasPrefix(msg, prefix) {
		return err
	}

	flagToken := strings.TrimSpace(strings.TrimPrefix(msg, prefix))
	flagToken = strings.Trim(strings.SplitN(flagToken, "=", 2)[0], "\"")
	command := strings.TrimLeft(flagToken, "-")
	if isRemovedSubcommand(command) {
		return removedSubcommandError(command)
	}
	if !isSubcommand(command) {
		return err
	}

	return fmt.Errorf("%s\nhint: `%s` is a subcommand, not a flag; use `mdtoc %s <file>`", msg, command, command)
}

func removedSubcommandError(command string) error {
	return fmt.Errorf("unknown command %q\nhint: use `mdtoc generate ...`; explicit `%s` is no longer needed", command, command)
}
