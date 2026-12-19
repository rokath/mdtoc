# mdtoc

[![Release](https://img.shields.io/github/v/release/rokath/mdtoc)](https://github.com/rokath/mdtoc/releases)
[![Commits Since Release](https://img.shields.io/github/commits-since/rokath/mdtoc/latest)](https://github.com/rokath/mdtoc/commits/main/)
[![GitHub Issues](https://img.shields.io/github/issues/rokath/mdtoc)](https://github.com/rokath/mdtoc/issues)
[![PRs Welcome](https://img.shields.io/badge/PRs-welcome-brightgreen.svg?style=flat-square)](https://makeapullrequest.com)
[![License](https://img.shields.io/github/license/rokath/mdtoc)](https://github.com/rokath/mdtoc)
[![Downloads](https://img.shields.io/github/downloads/rokath/mdtoc/total)](https://github.com/rokath/mdtoc/releases)
[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go)](https://go.dev/)
[![Go Report Card](https://goreportcard.com/badge/github.com/rokath/mdtoc)](https://goreportcard.com/report/github.com/rokath/mdtoc)
[![Coverage](https://coveralls.io/repos/github/rokath/mdtoc/badge.svg?branch=main)](https://coveralls.io/github/rokath/mdtoc?branch=main)
[![Pages](https://img.shields.io/badge/docs-GitHub%20Pages-blue)](https://rokath.github.io/mdtoc/)
[![Pages Workflow](https://github.com/rokath/mdtoc/actions/workflows/pages.yml/badge.svg)](https://github.com/rokath/mdtoc/actions/workflows/pages.yml)

[View Github Pages](https://rokath.github.io/mdtoc/)

>`mdtoc`: Markdown Table of Contents ☰ with numbering and stable anchor links
>
>**`generate`**, **`strip`** and **`check`** without turning your Markdown into a moving target.

<img src="./extension/mdtoc_mascot_1024.webp" width="600">

<details markdown="1"> <!-- parse this block as markdown -->
<summary><strong style="font-size: 1.25em;">Table of Contents</strong> <span style="font-size: 0.66em;">(click to expand)</span></summary>

<!-- mdtoc -->

* [1. Features](#features)
* [2. Install](#install)
  * [2.1. VS Code Extension](#vs-code-extension)
  * [2.2. Release Binaries (Linux, MacOS, Windows)](#release-binaries-linux-macos-windows)
  * [2.3. Darwin Setup](#darwin-setup)
  * [2.4. Build from source](#build-from-source)
* [3. Usage](#usage)
  * [3.1. Inspect the CLI](#inspect-the-cli)
  * [3.2. Use `docs/EXAMPLE.md` as a playground](#use-docsexamplemd-as-a-playground)
* [4. Managed Structure](#managed-structure)
* [5. Limits](#limits)
* [6. Documentation](#documentation)
  * [6.1. Specification](#specification)
  * [6.2. Comparison](#comparison)
* [7. Status](#status)

<!-- numbering=true min=2 max=4 slug=github anchor=true link=true toc=true bullets=auto -->
<!-- /mdtoc -->

</details>

## 1. <a id="features"></a>Features

* **easy** to use: `mdtoc MY.md`, single binary, also as **VS Code** [extension](https://marketplace.visualstudio.com/items?itemName=rokath.mdtoc)
  * same [binary](https://github.com/rokath/mdtoc/releases) in **scripts**, **CI** and as VS Code extension keeps **workflow aligned**
* **configurable**: CLI or edit generated config:

   ```txt
   <!-- numbering=true min=2 max=4 slug=github anchor=true link=true toc=true bullets=auto -->
   ```

  * `on|off` for **numbering**, **anchor**, **link**, **toc**
  * targets ATX headings (**min** `#` to **max** `######`)
  * **slug** profiles: `github`, `gitlab`, `crossnote`
  * auto or explicit (`*`, `-`, `+`) ToC **bullets** style
* **move** the generated ToC with its container to any place - it will be re-generated there
* **protects** non-generated content inside ToC area
  * generated content stays clearly separated from authored content
* works with **files** and Unix **pipes**
* **repeated headings** support
* Intentionally **ignored**:
  * **Setext**: `IGNORED Title` underlined with `===` or `---`
  * **fenced code blocks**: ```` ```txt ## IGNORED Title ``` ````
  * **HTML comments**: `<!-- ## IGNORED Title -->`
  * **exclusion regions**: `<!-- mdtoc off -->` ## IGNORED Title `<!-- mdtoc on -->`
  * **starting space**: `␠## IGNORED Title`
* deterministic and idempotent: **updates existing ToC**

## 2. <a id="install"></a>Install

### 2.1. <a id="vs-code-extension"></a>VS Code Extension

 CLI install: `code --install-extension rokath.mdtoc` **or** open _VS Code_, click _Extensions_, enter `mdtoc`: 

<img src="./docs/VS-Code-Extension.png" width="960">

### 2.2. <a id="release-binaries-linux-macos-windows"></a>Release Binaries (Linux, MacOS, Windows)

Download a prebuilt binary from [GitHub Releases](https://github.com/rokath/mdtoc/releases).

### 2.3. <a id="darwin-setup"></a>Darwin Setup

Homebrew tap install:

```bash
brew install rokath/tap/mdtoc
```

### 2.4. <a id="build-from-source"></a>Build from source

```bash
go build ./cmd/mdtoc
```

## 3. <a id="usage"></a>Usage

### 3.1. <a id="inspect-the-cli"></a>Inspect the CLI

```bash
mdtoc --help        # show compact CLI usage and commands
mdtoc --verbose     # show extended root help with command details
mdtoc <command> -v  # show the long help for one command
```

### 3.2. <a id="use-docsexamplemd-as-a-playground"></a>Use `docs/EXAMPLE.md` as a playground

```bash
mdtoc EXAMPLE.md                    # root mode: update an existing managed container or create a new one
mdtoc generate EXAMPLE.md -a false  # new ToC, use CLI or defaults, rewrite the config block
mdtoc check EXAMPLE.md              # fail in CI when ToC differs from the reconstructed ToC
mdtoc --update-only EXAMPLE.md      # hooks/editors: skip files without container (see user manual)
cat EXAMPLE.md | mdtoc              # dry-run
cat EXAMPLE.md | mdtoc strip > s.md # clear via Unix pipe and write to a different file
```

* Exactly one input source is allowed: piped `stdin` or file i/o (with or without `--file/-f`).
* Small CLI note: the Go-style one-dash long form such as `-toc off` is currently tolerated, but `--toc off` remains the documented form.

## 4. <a id="managed-structure"></a>Managed Structure

`mdtoc` uses an explicit container so generated content is easy to spot and safe to regenerate.

<details markdown="1">
<summary>(click to expand)</summary>

```md
<!-- mdtoc -->

* [About](#about)

<!-- numbering=true min=2 max=4 slug=github anchor=true link=true toc=true bullets=auto -->
<!-- /mdtoc -->
```

The heading title stays the source of truth. Numbers, inline anchors, and ToC entries are derived from it. With `anchor=false`, the ToC target follows the rendered heading text because no managed inline anchor exists. Use `slug=github|gitlab|crossnote` to control the renderer/profile-dependent link type generation.

The optional config block records the settings used for regeneration. `generate` uses current CLI flags or defaults and then rewrites that block when settings need to be persisted.

This means:

* the stored config is persisted generator input
* `check` validates against regenerated output
* changing generation can go through generate, or manual config edits

</details>

## 5. <a id="limits"></a>Limits

* repeated-heading links depend on occurrence order ([#8](https://github.com/rokath/mdtoc/issues/8))
  * Workaround: [example](./docs/EXAMPLE.md#chapter-a-about)
* The `check` command does not detect duplicate link anchors. See [#97](https://github.com/rokath/mdtoc/issues/97).
* By default, `anchor=true` generates ToC links that reliably work in any environment, but this reduces the readability of the raw Markdown document. A setting like `anchor=false numbering=false slug=crossnote` can work well in some renderers. Switching `numbering=on` there breaks the link stability promise, though. There is no universally best setting; you have to choose. See also [#94](https://github.com/rokath/mdtoc/issues/94).
* not a site generator
* not a Markdown formatter

## 6. <a id="documentation"></a>Documentation

### 6.1. <a id="specification"></a>Specification

* [mdtoc user manual](./docs/UserManual.md) - short usage guide and overview of all documents
* [mdtoc spec](./docs/spec.md)
* [mdtoc VS Code extension](./docs/VS-Code-Extension.md)
* [EXAMPLE.md](./docs/EXAMPLE.md)

### 6.2. <a id="comparison"></a>Comparison

* [mdtoc alternatives](./docs/alternatives.md)

## 7. <a id="status"></a>Status

```diff
+ READY TO USE +
```
