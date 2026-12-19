# mdtoc User Manual

This short manual is the entry point for using `mdtoc`. It summarizes the daily workflow and explains which other document to read for which question.

<!-- mdtoc -->

* [1. Quick start](#quick-start)
* [2. Commands](#commands)
* [3. Generate options](#generate-options)
* [4. Input and output](#input-and-output)
* [5. Exit codes](#exit-codes)
* [6. Documentation overview](#documentation-overview)

<!-- /mdtoc -->

## 1. <a id="quick-start"></a>Quick start

```bash
mdtoc MY.md          # create a ToC container, or update the existing one
mdtoc check MY.md    # verify in CI that the ToC is up to date
mdtoc strip MY.md    # remove generated ToC, numbers and anchors, keep the container
```

The first run inserts a managed container at the top of the document. Move it anywhere you like; later runs regenerate it in place. Settings are stored in the config comment inside the container, so repeated runs stay deterministic.

## 2. <a id="commands"></a>Commands

| Command                | Effect                                                                                     |
|------------------------|--------------------------------------------------------------------------------------------|
| `mdtoc <file>`         | Root mode: updates an existing valid container with its stored config, otherwise generates a new one. |
| `mdtoc generate <file>`| Generates with CLI options or defaults and rewrites the stored config.                    |
| `mdtoc check <file>`   | Compares the document with the regenerated result; never writes.                           |
| `mdtoc strip <file>`   | Removes generated artifacts but keeps the container and its config.                        |
| `mdtoc strip --raw <file>` | Removes the whole container, numbers and anchors, also from malformed containers.     |

Use `mdtoc --help`, `mdtoc --verbose`, or `mdtoc <command> --help --verbose` for the built-in help.

## 3. <a id="generate-options"></a>Generate options

| Option            | Default  | Meaning                                           |
|-------------------|----------|---------------------------------------------------|
| `--numbering`     | `on`     | heading numbers                                   |
| `--min-level`     | `2`      | lowest heading level in the ToC                   |
| `--max-level`     | `4`      | highest heading level in the ToC                  |
| `--slug`          | `github` | link target profile: `github`, `gitlab`, `crossnote` |
| `--anchor`        | `on`     | inline `<a id>` anchors in headings               |
| `--link`          | `on`     | ToC entries as links                              |
| `--toc`           | `on`     | render the ToC list at all                        |
| `--bullets`       | `auto`   | bullet character: `auto`, `*`, `-`, `+`           |

Passing any generate option in root mode forces a fresh generation with those options.

## 4. <a id="input-and-output"></a>Input and output

* A file given as positional argument or with `--file`/`-f` is updated in place.
* Piped `stdin` is processed and written to `stdout`, for example `cat MY.md | mdtoc` as a dry run.
* Exactly one input source is allowed per call; mixing a file and piped input is rejected.

## 5. <a id="exit-codes"></a>Exit codes

| Code | Meaning                                                                 |
|------|-------------------------------------------------------------------------|
| `0`  | success; for `check`: the document is up to date                        |
| `1`  | error, for example invalid arguments, unreadable input, or a missing or invalid container |
| `2`  | `check` only: the document differs from the regenerated result          |

## 6. <a id="documentation-overview"></a>Documentation overview

| Document | Read it when you want to |
|----------|--------------------------|
| [README](../README.md) | get the feature overview, installation options, and known limits |
| [spec.md](./spec.md) | look up the exact rules: managed container format, config keys, numbering, anchors, slug profiles, CLI contract |
| [EXAMPLE.md](./EXAMPLE.md) | try `mdtoc` on a playground file with ignored headings, code fences, and edge cases |
| [DEMO.md](./DEMO.md) | see a minimal file without container, handy for a first `mdtoc DEMO.md` run |
| [VS-Code-Extension.md](./VS-Code-Extension.md) | understand the VS Code extension: commands, bundled binary, `mdtoc.executable.customPath` setting |
| [alternatives.md](./alternatives.md) | compare `mdtoc` with other ToC tools |
| [extended_slug_rulesets.md](./extended_slug_rulesets.md) | read the design notes for future slug profiles; only `github`, `gitlab`, and `crossnote` are implemented today |
| [CHANGELOG](../CHANGELOG.md) | see what changed in each release |
