# Changelog

This file summarizes notable repository changes in a compact, release-oriented format.

## <a id='unreleased-changes'></a>Unreleased Changes

### <a id='unreleased-overview'></a>Unreleased Overview

### <a id='unreleased-git-log'></a>Unreleased Git Log

Used git range: `v1.0.4..HEAD`

```txt
```

## <a id='v1.0.4-changes'></a>v1.0.4 Changes (2026-12-19)

### <a id='v1.0.4-overview'></a>v1.0.4 Overview

* Fix [#137](https://github.com/rokath/mdtoc/issues/137): new `--update-only` switch for root mode and `check`, so hooks and editors can run `mdtoc` over all Markdown files. Documents without container stay untouched (a file is not written, `stdin` is copied to `stdout` byte-for-byte, `check` passes), valid containers are regenerated from their stored config, and malformed containers still fail with exit code `1`. The switch conflicts with generate options, rejects `--update-only=<value>`, tolerates `-update-only`, and is refused by `generate` and `strip`. Covered by file-level, stdin, argument-order, and spelling tests; documented in the spec, the README, and the user manual (new "Hooks and editors" section).
* Fix [#138](https://github.com/rokath/mdtoc/issues/138): file commands no longer hang when `stdin` is an open pipe without data, as left by many editors, hooks, and process spawners. The mixed-input probe from #55 now waits at most about 100 ms for the first `stdin` byte; piped content is still rejected as a second input source, read errors are still reported, and `stdin` mode keeps reading until EOF.
* Add `docs/UserManual.md`: a short usage guide (commands, options, input/output, exit codes) that links and briefly explains every document in `docs/`; linked from the README documentation section.
* Fix the README usage heading typo `.docs/EXAMPLE.md` → `docs/EXAMPLE.md` and regenerate the README ToC, which was stale since the #123 inline-code fix; `mdtoc check README.md` passes again.
* CLI binaries and the six platform-specific VS Code extension packages share release version `1.0.4`.
* Add `SECURITY.md` listing `1.0.3` as the supported version; the vulnerability reporting section is still the GitHub template placeholder.
* Bump the extension packaging tool `@vscode/vsce` from `^3.9.2` to `^4.1.1` (major version) in `extension/package.json`.
* Include the extension dependency updates merged since v1.0.3: `@azure/identity`, `@azure/msal-node`, `brace-expansion`, `fast-uri`, `markdown-it`, `minimatch`, `qs`, and `undici`; the indirect `glob` dependency was removed.

### <a id='v1.0.4-git-log'></a>v1.0.4 Git Log

Used git range: `v1.0.3..v1.0.4`

```txt
* a4a50a6 fix(cli): bound stdin mixed-input probe so idle pipes do not hang (#138)
* 4e1dfe2 release: prepare v1.0.4 extension version
* 7289ef6 release: prepare v1.0.4 changelog
* b7e4207 feat(cli): add --update-only to skip documents without container (#137)
* 429d36e docs(readme): fix EXAMPLE.md path typo and regenerate stale ToC
* da192f6 docs: add short user manual as entry point for docs/
* 8a51128 docs(changelog): record unreleased changes since v1.0.3
* 2305bec build(deps): bump the npm_and_yarn group across 1 directory with 2 updates
* 44f712e Revise supported versions in SECURITY.md
* e62dddc build(deps): bump @azure/msal-node and @azure/identity in /extension
* 56eb96e build(deps-dev): bump qs from 6.15.2 to 6.17.1 in /extension
* 23292bd build(deps-dev): bump undici from 7.30.0 to 7.30.1 in /extension
* 6dac371 build(deps-dev): bump fast-uri from 3.1.7 to 3.1.9 in /extension
* 5914784 build(deps-dev): bump markdown-it from 14.3.2 to 14.3.3 in /extension
* 8fe935a build(deps-dev): bump brace-expansion from 5.0.7 to 5.0.12 in /extension
```

## <a id='v1.0.3-changes'></a>v1.0.3 Changes (2026-10-15)

### <a id='v1.0.3-overview'></a>v1.0.3 Overview

* Fix [#123](https://github.com/rokath/mdtoc/issues/123): ToC labels preserve literal underscores, inline code, emphasis, escapes, entities, and authored whitespace. Brackets are safely escaped and nested link destinations are omitted.
* Anchor generation preserves literal and escaped identifier characters and decodes HTML entities outside code, with regression coverage for all slug profiles and file-based generate/strip/check workflows.
* CLI binaries and the six platform-specific VS Code extension packages share release version `1.0.3`.
* Include the extension dependency updates merged since v1.0.2: `@vscode/vsce`, `brace-expansion`, `fast-uri`, `form-data`, `js-yaml`, `linkify-it`, `markdown-it`, and `undici`.

### <a id='v1.0.3-git-log'></a>v1.0.3 Git Log

Used git range: `v1.0.2..v1.0.3`

```txt
* ff52cd5 fix: preserve heading markup and identifier anchors (#123)
* f15097d build(deps-dev): bump markdown-it from 14.2.0 to 14.3.2 in /extension
* 594e29a build(deps-dev): bump undici from 7.29.0 to 7.30.0 in /extension
* 3b60488 build(deps-dev): bump js-yaml from 4.3.1 to 4.3.2 in /extension
* e985ed7 build(deps-dev): bump fast-uri from 3.1.5 to 3.1.7 in /extension
* 60238a6 build(deps-dev): bump js-yaml from 4.3.0 to 4.3.1 in /extension
* bc412d6 build(deps-dev): bump fast-uri from 3.1.2 to 3.1.5 in /extension
* a30ed1b build(deps-dev): bump undici from 7.25.0 to 7.29.0 in /extension
* ce64936 build(deps-dev): bump linkify-it from 5.0.0 to 5.0.2 in /extension
* a91b41b build(deps): bump brace-expansion and @vscode/vsce in /extension
* 53a8f32 build(deps-dev): bump js-yaml from 4.1.1 to 4.3.0 in /extension
* e92684f build(deps-dev): bump form-data from 4.0.5 to 4.0.6 in /extension
* d2509b1 build(deps-dev): bump markdown-it from 14.1.1 to 14.2.0 in /extension
```

## <a id='v1.0.2-changes'></a>v1.0.2 Changes (2026-05-31)

### <a id='v1.0.1-overview'></a>v1.0.2 Overview

Trouble Shooting Chapter added to ./extension/README.md

### <a id='v1.0.1-git-log'></a>v1.0.2 Git Log

```txt
80f7fc5 Trouble Shooting Chapter added
```

## <a id='v1.0.1-changes'></a>v1.0.1 Changes (2026-05-30)

### <a id='v1.0.1-overview'></a>v1.0.1 Overview

* Generated ToC links now reuse explicit managed anchor IDs when `anchor=true`:
  * `numbering=true` still affects ToC labels and heading display text
  * link targets stay tied to the generated unnumbered `<a id="..."></a>` values
  * duplicate headings keep matching ToC and anchor suffixes such as `summary` and `summary-1`
* VS Code Marketplace publishing is more robust:
  * VSIX publishing now retries transient `vsce publish` failures
  * already-published package responses are treated as non-fatal after the VSIX assets have been validated
* Extension development dependency lockfile updates:
  * `qs` was updated from `6.15.1` to `6.15.2`
  * `tmp` was updated from `0.2.5` to `0.2.7`

### <a id='v1.0.1-git-log'></a>v1.0.1 Git Log

Used git range: `v1.0.0..HEAD`

```txt
* 838007c Issue #109 fixed
* 7a37122 Merge pull request #108 from rokath/dependabot/npm_and_yarn/extension/tmp-0.2.7
* afcaafb Merge pull request #107 from rokath/dependabot/npm_and_yarn/extension/qs-6.15.2
* 57f2cc9 build(deps-dev): bump tmp from 0.2.5 to 0.2.7 in /extension
* c4aae24 build(deps-dev): bump qs from 6.15.1 to 6.15.2 in /extension
* e173126 Merge pull request #106 from rokath/dev
* b9c11fa retry logic added for poblishing
```

## <a id='v1.0.0-changes'></a>v1.0.0 Changes (2026-05-20)

### <a id='1.0.0-overview'></a>v1.0.0 Overview

* The VS Code command menue now shows "mdtoc: Generate" instead of  "mdtoc: mdtoc: Generate"

### <a id='v1.0.0-git-log'></a>v1.0.0 Git Log

Used git range: `v0.3.3..HEAD`

```txt
* 9f7a1bc VS Code extension command palette now without doubled "mdtoc:"
* c56c32a Merge branch 'main' into dev
```

## <a id='v0.3.3-changes'></a>v0.3.3 Changes (2026-05-13)

### <a id='v0.3.3-overview'></a>v0.3.3 Overview

* The CLI UX now consistently centers on `generate`, `check`, and `strip`:
  * explicit `regen` and `refresh` subcommands were removed from the public interface
  * root-mode `mdtoc FILE.md` still keeps its existing behavior and updates an existing managed container or creates a new one
  * direct legacy calls now fail with a clear hint to use `mdtoc generate ...`
* Repository documentation and examples were tightened further:
  * the root and extension READMEs now explain the current config and command model more clearly
  * `docs/EXAMPLE.md` was expanded, broken links were corrected, and the VS Code extension documentation is now surfaced more explicitly
  * wording around duplicate ToC links, configurable options, and current CLI usage was clarified across the docs

### <a id='v0.3.3-git-log'></a>v0.3.3 Git Log

Used git range: `v0.3.2..HEAD`

```txt
* 04032df Update README.md limits
* 62e5623 Update README.md limits
* 086af3a Duplicate ToC links explanation in README
* 8e425ea Merge pull request #98 from rokath/dev
* 2549f0b EXAMPLE.md enriched
* 6593dd4 Merge pull request #99 from rokath/dev
* 1f44736 Focussed on generrate only
* ea42a86 Merge pull request #100 from rokath/dev
* 3221766 README.md shows vsXode install explicit
* e380954 Merge pull request #101 from rokath/dev
* eef40d3 README.md linted
* 15baa40 Linted extension/README.md
* 4f92505 Broken Link fixed, EXAMPLE.md as link
* 70f2ea2 Clarify configurable options in README
* 13b555a Merge branch 'main' into dev
* 39e8dfd Layout sightly improved
* 2e95a73 documented UX now without regen/refresh
* 74b8324 Legacy code for regen/renew removed
* 175b93c minor textual improvements
```

## <a id='v0.3.2-changes'></a>v0.3.2 Changes (2026-05-09)

### <a id='v0.3.2-overview'></a>v0.3.2 Overview

* GitHub-compatible slug generation now removes punctuation instead of turning it into hyphens, and preserves literal repeated spaces and hyphens as separate slug characters:
  * punctuation such as `.` and `+` is removed before slug characters are emitted
  * literal spaces become literal hyphens, so repeated spaces remain visible in the slug
  * `-` and `_` stay intact, and duplicate anchors continue to get `-1`, `-2`, ...
* The surrounding docs and extension setup were refreshed around the slug fix:
  * the extension dev dependency `fast-uri` was bumped from `3.1.0` to `3.1.2`
  * the README comparison-table numbering and slug explanations were corrected
  * the project animation asset was updated

### <a id='v0.3.2-git-log'></a>v0.3.2 Git Log

Used git range: `v0.3.1..v0.3.2`

```txt
* 8103f7d Fix table of contents numbering for comparison section
* 7654321 build(deps-dev): bump fast-uri from 3.1.0 to 3.1.2 in /extension
* 4d167a8 Update README.md
* 28b809d Update README.md
* 496c98c Merge pull request #92 from rokath/dependabot/npm_and_yarn/extension/fast-uri-3.1.2
* f197dad fix(slug): correct github punctuation handling
* bef6dec docs(slug): align github rules with issue 93
* 8c7ecb0 Merge pull request #95 from rokath/dev
* 6dd4ff8 Animation updated
* 0346232 docs(changelog): prepare v0.3.2
* 37f91e3 release: prepare v0.3.2 extension version
* 4490b98 Merge pull request #96 from rokath/dev
```

## <a id='v0.3.1-changes'></a>v0.3.1 Changes (2026-05-08)

### <a id='v0.3.1-overview'></a>v0.3.1 Overview

* Generated ToC blocks are now surrounded by one blank line on both sides:
  * the managed ToC stays visually separated from surrounding prose
  * the container layout remains stable when `generate`, `regen`, or `strip` rewrites the document
* Strip now uses the same protection contract as generate and regen:
  * authored or otherwise non-generated lines in the managed ToC area are kept inside `<!-- preserved by mdtoc -->`
  * generated ToC entries, heading numbers, and managed inline anchors are still removed
* The example and docs set around the workflow was refreshed:
  * `docs/EXAMPLE.md` was moved into `./docs` and expanded further
  * the docs now include explicit guidance for repeated headings

### <a id='v0.3.1-git-log'></a>v0.3.1 Git Log

Used git range: `v0.3.0..v0.3.1`

```txt
* f22e16e EXAMPLE.md edited and moved into ./docs
* 7f7294e repeated headings hint added
* 31fd3d6 fix(strip): preserve foreign toc content
* 30f688e docs(changelog): include strip protection in v0.3.0
* 8dc2218 Merge pull request #90 from rokath/dev
* cf8dffc fix(mdtoc): surround generated toc with blank lines
* 00f39a7 docs(changelog): prepare v0.3.1 notes
* 22a3b2c release: prepare v0.3.1 extension version
* 8957841 Merge pull request #91 from rokath/dev
```

## <a id='v0.3.0-changes'></a>v0.3.0 Changes (2026-05-08)

### <a id='v0.3.0-overview'></a>v0.3.0 Overview

* VS Code extension packaging was extended further:
  * `extension/scripts/package-release.mjs` now also stages and packages a dedicated `mdtoc-vscode-win32-arm64.vsix`
  * the Marketplace publish workflow now expects six VSIX assets instead of five
  * the release footer examples now list the new `win32-arm64` package
* Local builds now report a concrete build date:
  * when `date` is not injected by GoReleaser, `mdtoc --version` falls back to the installed executable's modification time instead of printing `date: unknown`
  * the fallback is normalized to UTC RFC3339 and covered by a command-level regression test
* The managed config interface was redesigned around compact `key=value` HTML comments:
  * the stored config is now optional; deleting it makes `regen` and `check` use defaults
  * `anchor` is now a Boolean (`true|false|on|off`) and `slug=github|gitlab|crossnote` selects the slug algorithm independently
  * `link=true|false` now controls whether ToC entries are rendered as Markdown links or plain text
  * obsolete `state`, `container-version`, and legacy `mdtoc-config` compatibility were removed
* `anchor=false` ToC targets now use the active slug profile and the rendered heading text:
  * default `slug=github` keeps number separators, for example `1.1. API` -> `#1-1-api`
  * `slug=crossnote` covers Markdown Preview Enhanced / Crossnote behavior, including ATX closing hash markers such as `## An ATX title with closing hash markers  ####` -> `#an-atx-title-with-closing-hash-markers--`
  * dedicated unit and CLI workflow tests cover renderer-style targets, Unicode retention, and collision handling for numbered headings
* Boolean option parsing was normalized across CLI and stored config:
  * `on|true` normalize to `true`, and `off|false` normalize to `false`
  * virtual file-based workflow tests cover both CLI values and stored config values

### <a id='v0.3.0-git-log'></a>v0.3.0 Git Log

Used git range: `v0.2.9..v0.3.0`

```txt
* 7f7294e repeated headings hint added
* f22e16e EXAMPLE.md edited and moved into ./docs
* a56d255 release: prepare v0.3.0 extension version
* bea366c v0.3.0 prepare
* baa7ee6 docs(changelog): document unreleased updates
* d4aca4f feat(mdtoc): implement compact config interface
* 4eb54a9 fix(cli): report date for local builds
* a69435f docs(agents): require detailed Go comments
* 2297082 Update EXAMPLE.md
* 624a158 minor linting
* f27580c vsix `win32-arm64` package included
```

## <a id='v0.2.9-changes'></a>v0.2.9 Changes (2026-05-07)

### <a id='v0.2.9-overview'></a>v0.2.9 Overview

* `anchor=off` now generates renderer-style ToC link targets from the rendered heading text instead of reusing the inline-anchor slug logic:
  * numbered headings such as `1.1. API` now link as `#11-api` in the managed ToC, which matches VS Code-style preview renderers more closely
  * title-leading digits remain separated from the numbering prefix in generated link targets, for example `1.1. 2025 Roadmap` -> `#11-2025-roadmap`
  * dedicated unit and CLI workflow tests now cover renderer-style `anchor=off` targets, Unicode retention, and collision handling for numbered headings
* Repository metadata and docs were aligned with the published project identity:
  * the Go module path now uses `github.com/rokath/mdtoc` instead of the placeholder `example.com/mdtoc`
  * the repository and extension READMEs now describe the `anchor=off` behavior and config workflow more accurately
* Repository workflow guidance was hardened further:
  * `AGENTS.md` now requires an explicit branch check before `git add`, `git commit`, merge, reset, or push operations
  * a plain user request such as `commit` or `push` is now documented as insufficient permission for landing work on `main`
  * `releaseHelper.sh` now prepares `extension/package.json` and `extension/package-lock.json` for the target release version before it stops on a non-`main` branch, so the version-alignment commit can be merged through the normal PR flow
* VS Code extension packaging now supports `linux-arm64`:
  * `extension/scripts/package-release.mjs` now stages and packages a dedicated `mdtoc-vscode-linux-arm64.vsix`
  * the Marketplace publish workflow now expects five VSIX assets instead of four
  * the VS Code extension MVP docs and release footer examples now list the new `linux-arm64` package
* Fenced-code ignored-region parsing was hardened for nested fence content:
  * a shorter inner fence marker inside a longer fenced code block no longer closes the outer ignored region early
  * regression tests now cover heading parsing, ToC generation, and bullet auto-detection for nested-fence content
* `anchor=on` is now accepted as a compatibility alias for `anchor=github`:
  * CLI parsing and stored config parsing now normalize `on` and `true` to canonical `anchor=github`
  * virtual file-based workflow tests now cover both `generate --anchor on|true` and `regen` from a document that stores `anchor=on|true`

### <a id='v0.2.9-git-log'></a>v0.2.9 Git Log

Used git range: `v0.2.8..v0.2.9`

```txt
* 6199c79 (tag: v0.2.9) Merge pull request #83 from rokath/dev
* 23e3441 v0.2.9 prepare
* 92ea60d Merge pull request #82 from rokath/dev
* 573bd1a v0.2.9 release prepare
* 99d039a Animation updated with new functionality
* 5562dea Merge pull request #81 from rokath/dev
* d3bb4a8 feat(anchor): accept on/true aliases for github (#78)
* bcd4ff3 docs(agents): require issue references in commit messages
* d24cb46 fix(parser): handle nested fenced code blocks (#77)
* 783e491 feat(extension): support linux-arm64 VSIX packaging
* 9d11193 Merge pull request #79 from rokath/dev
* b2521fc clearer now
* 03c6c6e (main) Merge pull request #76 from rokath/dev
* fd32b27 minor corrections
* 6be809e Docs: harden main branch workflow guardrails
* ed39a74 Merge accidental main commits into dev
* 941496e Layout slightly changed
* a062a66 Docs: update extension README
* af16fc4 Fix anchor-off ToC targets and module path
* 3f08d29 renamed in less critical name
* 1064395 (tag: v0.2.6) release: prepare v0.2.6 extension version
```

## <a id='v0.2.8-changes'></a>v0.2.8 Changes (2026-05-05)

### <a id='v0.2.8-overview'></a>v0.2.8 Overview

* The VS Code extension README image rendering was hardened:
  * `extension/README.md` now uses explicit GitHub `https` image URLs for the mascot image and animated demo instead of relying on local relative image paths inside the Marketplace/extension README renderer

### <a id='v0.2.8-git-log'></a>v0.2.8 Git Log

Used git range: `v0.2.7..v0.2.8`

```txt
* 06f8309 2026-05-05 docs(extension): use absolute README image URLs
```

## <a id='v0.2.7-changes'></a>v0.2.7 Changes (2026-05-05)

### <a id='v0.2.7-overview'></a>v0.2.7 Overview

* VS Code Marketplace publishing was hardened:
  * `publish-vscode-marketplace.yml` now performs stricter VSIX discovery, ZIP validation, and package metadata inspection before attempting publication
  * failed Marketplace publishes now emit clearer diagnostics so duplicate-version, target, or API issues are easier to distinguish from packaging problems
* The VS Code extension now includes a Marketplace icon:
  * `extension/package.json` now points to `extension/mdtoc_icon_128.png`
* Repository examples were renamed:
  * `EXAMPLE.md` was renamed without content changes

### <a id='v0.2.7-git-log'></a>v0.2.7 Git Log

Used git range: `v0.2.6..v0.2.7`

```txt
* 17d7504 2026-05-05 vsix icon added
* 24e98ce 2026-05-05 renamed
* 80e2860 2026-05-05 publish script with more checks
```

## <a id='v0.2.6-changes'></a>v0.2.6 Changes (2026-05-05)

### <a id='v0.2.6-overview'></a>v0.2.6 Overview

* Release-process guidance was aligned with the protected `main` branch:
  * `AGENTS.md` now states explicitly that `origin/main` should be treated as protected and that release preparation should follow a PR-based flow
  * `releaseHelper.sh` now prints non-`main`/PR-based next steps instead of suggesting a direct push to `origin/main`
* Manual release workflows were hardened against the wrong checkout ref:
  * `goreleaser.yml` now requires an explicit `tag` input, checks out that release tag directly, and verifies that the checked-out commit matches the requested tag before building or uploading assets
  * `publish-vscode-marketplace.yml` now also checks out the resolved release tag directly instead of implicitly using the workflow's default branch checkout
* The VS Code extension README was corrected and polished:
  * the broken animation reference was replaced with a valid embedded image tag
  * obvious wording and capitalization errors were corrected in the user-facing extension documentation

### <a id='v0.2.6-git-log'></a>v0.2.6 Git Log

Used git range: `v0.2.5..v0.2.6`

```txt
* <pending>
```

## <a id='v0.2.5-changes'></a>v0.2.5 Changes (2026-05-05)

### <a id='v0.2.5-overview'></a>v0.2.5 Overview

* The VS Code extension Marketplace presentation was tightened:
  * `extension/README.md` was rewritten for the in-product and Marketplace extension view instead of local developer workflow notes
  * the extension README now repeats the core `mdtoc` feature set, explains usage through the Command Palette and the editor context menu, and links to the canonical GitHub repository
  * the extension README now states that the same `mdtoc` binary can also be used directly in scripts and CI outside VS Code
  * developer-oriented extension notes were moved into a dedicated `extension/DEVELOPMENT.md`
* The VS Code extension metadata was broadened:
  * `extension/package.json` now uses a more descriptive Marketplace display name and description around Markdown ToC generation, stripping, configuration, numbering, and slug options
* The repository README now advertises the VS Code extension explicitly in the main feature list

### <a id='v0.2.5-git-log'></a>v0.2.5 Git Log

Used git range: `v0.2.4..v0.2.5`

```txt
* <pending>
```

## <a id='v0.2.4-changes'></a>v0.2.4 Changes (2026-05-04)

### <a id='v0.2.4-overview'></a>v0.2.4 Overview

* VS Code Marketplace publishing was automated:
  * a dedicated GitHub Actions workflow now runs when a GitHub Release is published
  * the same workflow also supports manual `workflow_dispatch` runs with explicit `tag` and `publish` inputs for controlled testing
  * it downloads the four VSIX assets from the release and publishes each package to the VS Code Marketplace with `VSCE_PAT`
* The VS Code extension Marketplace metadata was finalized:
  * the extension `name` now uses `mdtoc`
  * the extension `displayName` now uses `mdtoc - Markdown ToC with Renumbering-Safe Links` to avoid a Marketplace name collision
  * the extension description now states that it generates and strips stable Markdown tables of contents from VS Code
* Repository workflow guidance was tightened:
  * `AGENTS.md` now explicitly forbids direct edits or commits on `main` unless the user asks for work on `main`

### <a id='v0.2.4-git-log'></a>v0.2.4 Git Log

Used git range: `v0.2.3..v0.2.4`

```txt
* adfed21 2026-05-04 vsCode publish prepare
* 6d95571 2026-05-04 docs(agents): require explicit approval for main edits
* ef168be 2026-05-04 ci(vscode): add manual marketplace publish trigger
* c34f745 2026-05-04 description adapted
* 414ee6a 2026-05-04 Name changed to toc4md
* 7503d49 2026-05-04 name chenged from toc4md into mdtoc123
* 873ae1c 2026-05-04 id=mdtoc
```

## <a id='v0.2.3-changes'></a>v0.2.3 Changes (2026-05-04)

### <a id='v0.2.3-overview'></a>v0.2.3 Overview

* Release automation and guidance were tightened:
  * the GoReleaser release notes footer was extended in `.goreleaser.yaml`
  * the old `setReleaseTag.sh` flow was replaced by a single repository-root `releaseHelper.sh` that prepares extension versions and local tags in one guarded step
  * the helper now reports concrete next steps when a release still has to move from `dev` to `main` and checks `CHANGELOG.md` before remote fetches and tag roundtrips
  * `AGENTS.md` and `extension/README.md` now document the release-preparation flow more explicitly
* The VS Code extension command model was simplified:
  * the extension now exposes only `Generate ToC` and `Strip ToC`
  * `Generate ToC` now runs the CLI in root mode so existing valid managed containers reuse their stored config automatically
  * the extension leaves the document unchanged when the CLI reports an invalid container or another execution error

### <a id='v0.2.3-git-log'></a>v0.2.3 Git Log

Used git range: `v0.2.2..v0.2.3`

```txt
* 6e3c4ae 2026-05-02 release footer extended
* dbcfabf 2026-05-04 release helper added
* 51865d5 2026-05-04 feat(extension): simplify VS Code command surface
* 553a994 2026-05-04 docs(release): improve helper guidance for missing changelog
```

## <a id='v0.2.2-changes'></a>v0.2.2 Changes (2026-05-02)

### <a id='v0.2.2-overview'></a>v0.2.2 Overview

* VS Code extension groundwork was added:
  * a new `extension/` workspace now provides a desktop-only MVP scaffold with commands for `generate`, `regen`, `strip`, `check`, and `showVersion`
  * the extension resolves `mdtoc` via `customPath -> bundled binary`, applies document changes through `stdin`/`stdout`, and documents the MVP contract in a dedicated spec
  * the MVP spec link in `README.md` now points to a short English version in `docs/vscode-extension-mvp.md`, including the end-user `Install from VSIX...` step
  * a new `package:release` extension script now stages binaries from the GoReleaser `dist/` archives and packages all four MVP VSIX targets in one pass
  * the release workflows now build and upload per-platform VSIX artifacts for `darwin-x64`, `darwin-arm64`, `linux-x64`, and `win32-x64`
  * local developer ergonomics were improved with an `F5` launch configuration and explicit README guidance for testing through either the Extension Development Host or a locally installed VSIX
* CLI naming became a bit more forgiving:
  * `refresh` is now accepted as an alias for the `regen` subcommand
  * the documented CLI surface still keeps `regen` as the canonical command name
* Documentation paths were shortened and clarified:
  * the primary docs now live at `docs/spec.md`, `docs/alternatives.md`, and `docs/vscode-extension-mvp.md`
  * `README.md`, `index.md`, and current changelog references now point to the shorter document paths
  * the VS Code extension MVP document now expands `MVP` as `Minimum Viable Product`
* Release preparation rules were tightened:
  * `AGENTS.md` now requires explicit `CHANGELOG.md` review before relevant commits, not only before push or tag
  * release-preparation commits now require an already prepared version section, correct git range, and a reset `Unreleased Changes` section
  * extension build artifacts such as `extension/bin/`, `extension/out/`, and `extension/.tmp/` are now ignored

### <a id='v0.2.2-git-log'></a>v0.2.2 Git Log

Used git range: `v0.2.1..v0.2.2`

```txt
* 1d77840 2026-05-02 docs: shorten docs paths and retire German drafts
* 0241f58 2026-05-02 feat(extension): add VS Code MVP and VSIX release flow
* 0ffd65d 2026-05-02 feat(cli): add refresh alias and subcommand-flag hints
```

## <a id='v0.2.1-changes'></a>v0.2.1 Changes (2026-04-25)

### <a id='v0.2.1-overview'></a>v0.2.1 Overview

* CLI file handling became more flexible:
  * positional file arguments are now accepted alongside `--file/-f` for `generate`, `regen`, `strip`, and `check`
  * root mode now dispatches automatically to `regen` for valid managed input without generate overrides and to `generate` otherwise
  * root mode and explicit subcommands now reject conflicting input sources such as positional file plus `--file`, or file input plus piped stdin
  * file-backed commands now tolerate empty redirected `stdin` so CI shells can run `-f/--file` workflows without false mixed-input failures
  * new CLI workflow tests cover root-mode dispatch, positional file support, and input-source conflict handling with the virtual filesystem helpers
* CLI input validation and upgrade guidance were tightened:
  * commands now reject mixed input from piped stdin together with `--file/-f` instead of silently ignoring stdin
  * config length errors now hint that the document may require a newer `mdtoc` version when a versioned container format is detected
  * tests now cover mixed-input rejection for `generate`, `regen`, `strip`, and `check`
* GitLab anchor generation was implemented:
  * `--anchor gitlab` now derives heading IDs with a GitLab-specific profile instead of behaving like `github`
  * tests now cover documented GitHub/GitLab differences and a file-level generate workflow for a punctuation-sensitive heading
  * `README.md` and the specification now document the GitLab profile and link to a stable reference section
* The documentation set was consolidated:
  * the specification was brought back in sync with the current implementation, including config normalization, legacy v1 containers, bullet auto-detection, `regen`, and `strip --raw` fallback behavior
  * the alternatives page was reduced to a more compact comparison overview
  * README usage wording and extension planning notes were clarified

### <a id='v0.2.1-git-log'></a>v0.2.1 Git Log

Used git range: `v0.2.0..v0.2.1`

```txt
* 627cfd1 2026-04-23 docs(changelog): add missing v0.2.0 notes
* c22a117 2026-04-24 feat(anchor): implement GitLab slug profile
* 29a434d 2026-04-24 docs(alternatives): replace tools comparison pages
* a9902d2 2026-04-24 docs(spec): align behavior reference with implementation
* d5efef8 2026-04-24 Add usage instruction for mdtoc
* 752e00b 2026-04-24 Clarify GitLab heading ID behavior in README
* ded9549 2026-04-24 docs: add German VS Code extension notes
* e9449f8 2026-04-24 fix(cli): reject mixed stdin and file input
* 2b792a7 2026-04-25 feat(cli): add root dispatch and positional file input
* 55ab000 2026-04-25 fix(cli): allow --file with empty redirected stdin
* c306649 2026-04-25 docs(internal): clarify type field semantics
```

## <a id='v0.2.0-changes'></a>v0.2.0 Changes (2026-04-23)

### <a id='v0.2.0-overview'></a>v0.2.0 Overview

* Release notes formatting was corrected:
  * the GoReleaser footer now escapes the macOS `- OR -` separator so it renders as intended in published release notes
* Managed config handling was versioned and normalized:
  * new managed config blocks now write `container-version=v2`
  * legacy config blocks without a version remain readable as implicit `v1`
  * persisted boolean config values now normalize to `true|false`, while `anchor` normalizes to `github|gitlab|off`
  * the CLI accepts `on|off|true|false` for boolean flags and accepts `false` as an alias for `--anchor off`
  * the deprecated `--anchors` CLI flag was removed

### <a id='v0.2.0-git-log'></a>v0.2.0 Git Log

Used git range: `v0.1.8..v0.2.0`

```txt
* 498156a 2026-04-23 docs(changelog): record config normalization changes
* 579450c 2026-04-23 config: canonicalize bool and anchor values
* 03f44f9 2026-04-23 format: version managed config and refine anchor mode
* 74bddc1 2026-04-23 docs(release): escape footer separator
```

## <a id='v0.1.8-changes'></a>v0.1.8 Changes (2026-04-23)

### <a id='v0.1.8-overview'></a>v0.1.8 Overview

* Homebrew release auditing was corrected:
  * the version assertion now normalizes the release tag from `vX.Y.Z` to `X.Y.Z` before comparing it with `mdtoc --version`

### <a id='v0.1.8-git-log'></a>v0.1.8 Git Log

Used git range: `v0.1.7..v0.1.8`

```txt
* 048587c 2026-04-23 fix(ci): normalize Homebrew audit version check
```

## <a id='v0.1.7-changes'></a>v0.1.7 Changes (2026-04-23)

### <a id='v0.1.7-overview'></a>v0.1.7 Overview

* Homebrew release auditing was simplified:
  * the macOS Homebrew audit now uses the minimal user-facing path with `brew tap rokath/tap`
  * unnecessary cleanup steps were removed so the CI path stays aligned with `brew install rokath/tap/mdtoc`
* Release notes were refined:
  * the GoReleaser release footer now includes the Homebrew install command `brew install rokath/tap/mdtoc`
* Repository release-process guidance was tightened:
  * `AGENTS.md` now requires changelog reconciliation with `origin/main` before continuing from a structurally older release-preparation state
  * `CHANGELOG.md` was restored so `v0.1.5` and `v0.1.6` remain present as explicit version sections

### <a id='v0.1.7-git-log'></a>v0.1.7 Git Log

Used git range: `v0.1.6..v0.1.7`

```txt
* fb89a76 2026-04-23 docs(agents): require changelog sync with main
* 3c606ce 2026-04-23 docs(changelog): restore v0.1.5 and v0.1.6 sections
* 4229466 2026-04-23 fix(ci): simplify Homebrew release audit
```

## <a id='v0.1.6-changes'></a>v0.1.6 Changes (2026-04-23)

### <a id='v0.1.6-overview'></a>v0.1.6 Overview

* Homebrew release auditing was corrected:
  * the macOS Homebrew audit now uses the canonical tap command `brew tap rokath/tap`
  * this matches the documented user install path and avoids a false-negative audit failure

### <a id='v0.1.6-git-log'></a>v0.1.6 Git Log

Used git range: `v0.1.5..v0.1.6`

```txt
* 7760117 2026-04-22 fix(ci): use canonical Homebrew tap command
```

## <a id='v0.1.5-changes'></a>v0.1.5 Changes (2026-04-22)

### <a id='v0.1.5-overview'></a>v0.1.5 Overview

* `strip --raw` was hardened:
  * it now falls back to tolerant container removal when strict config parsing fails for malformed or future managed containers
  * fallback stripping still removes managed numbering and inline anchors from headings after the container is removed
  * new regression tests cover future-version config lines, unknown config keys, malformed config blocks, and a file-level CLI fallback path
* Repository testing guidance was tightened:
  * `AGENTS.md` now requires a file-level test by default for CLI file workflow and file-backed command changes
  * virtual filesystem test helpers should be preferred over OS-level files when feasible
* Homebrew distribution support was added:
  * GoReleaser now publishes a formula for `mdtoc` into `rokath/homebrew-tap`
  * the release workflow now documents the required `HOMEBREW_TAP_GITHUB_TOKEN` secret for cross-repository publishing
  * the README now documents the intended install command `brew install rokath/tap/mdtoc`
* Homebrew release auditing was added:
  * the manual `release-audit` workflow now runs a macOS Homebrew install audit against `brew install rokath/tap/mdtoc`
  * the audit verifies that the installed Homebrew binary matches the latest GitHub release tag and passes the shared smoke-test fixture

### <a id='v0.1.5-git-log'></a>v0.1.5 Git Log

Used git range: `v0.1.4..v0.1.5`

```txt
* e15ccd6 2026-04-22 ci: audit Homebrew installation path
* dc13519 2026-04-22 distribution: add Homebrew tap publishing path
* 8ca3e1e 2026-04-22 docs(agents): require file-level workflow tests by default
* cb57d2b 2026-04-22 fix(strip): harden raw strip fallback
```

## <a id='v0.1.4-changes'></a>v0.1.4 Changes (2026-04-22)

### <a id='v0.1.4-overview'></a>v0.1.4 Overview

* Pull request install verification was added:
  * a dedicated `install-checks` GitHub Actions workflow now builds release-style snapshot archives on pull requests
  * the workflow uploads deterministic Linux, macOS, and Windows artifacts for downstream validation jobs
  * separate Ubuntu, macOS, and Windows jobs now unpack the PR-built archives and verify that the shipped binary starts successfully
  * the install jobs now reuse a checked-in smoke-test fixture that exercises repeated headings, numbered headings, exclusions, fenced code, and `+` bullet auto-detection
  * managed ToC preservation now recognizes generated `*`, `-`, and `+` list entries consistently, and Go tests cover fixture-based `generate` plus `check` file workflows
* Published release auditing was added:
  * a separate manual `release-audit` workflow now downloads the latest published Linux and Windows release artifacts from GitHub Releases
  * the workflow verifies `mdtoc --version` plus the shared generate/check smoke-test flow against the checked-in install fixture
* Linux packaging support was expanded:
  * GoReleaser now emits `.deb`, `.rpm`, and `.apk` artifacts for the initial supported Linux package targets
  * Debian, RPM, and Alpine package metadata is now defined explicitly for `mdtoc`, including package name, homepage, license, install path, and shipped license file
  * pull request install checks now install the generated Debian, RPM, and Alpine packages and run the shared smoke-test flow against the installed `/usr/bin/mdtoc`
* README guidance was refined:
  * the feature list now calls out the single-binary, no-external-tools setup
  * usage examples now show safe pipe output to a different file and a simple stdin dry-run pattern

### <a id='v0.1.4-git-log'></a>v0.1.4 Git Log

Used git range: `v0.1.3..v0.1.4`

```txt
* fec53b0 2026-04-22 ci: test Alpine APK installation
* c1c78d0 2026-04-22 packaging: add Alpine APK package artifacts
* b7a5053 2026-04-22 ci: test RPM package installation
* 6eded44 2026-04-21 packaging: add RPM package artifacts
* 26a7148 2026-04-21 ci: test Debian package installation
* e70bba4 2026-04-21 packaging: add Debian package artifacts
* 9e35f05 2026-04-21 ci: add manual release audit workflow
* 358a3f4 2026-04-21 fix(toc): preserve generated bullet variants
* 418d925 2026-04-21 ci: add install smoke-test fixture
* 3adfb8f 2026-04-21 ci: add PR install-checks workflow
* 9a77d54 2026-04-21 docs(changelog): add missing v0.1.3 notes
* fe142b1 2026-04-21 docs(readme): refine features and usage examples
```

## <a id='v0.1.3-changes'></a>v0.1.3 Changes (2026-04-21)

### <a id='v0.1.3-overview'></a>v0.1.3 Overview

* ToC bullet handling was improved:
  * `generate` now auto-detects the dominant unordered-list bullet style from normal document content
  * supported bullet styles are `*`, `-`, and `+`
  * ties are resolved deterministically with `*` > `-` > `+`
  * `--bullets` and `-b` now allow forcing a specific ToC bullet style or keeping `auto`
  * workflow regression tests now verify that managed ToC bullets are not counted during `auto` detection and that legacy containers without `bullets=` stay on `*`
* Markdown heading exclusion support was added:
  * `<!-- mdtoc off -->` and `<!-- mdtoc on -->` now exclude heading regions from ToC generation and managed heading rewrites
  * a missing `<!-- mdtoc on -->` is accepted and keeps the exclusion active until end of file
* README guidance was refined:
  * handling of repeated headings was clarified
  * bullet-style detection wording was corrected and duplicate command wording was removed

### <a id='v0.1.3-git-log'></a>v0.1.3 Git Log

Used git range: `v0.1.2..v0.1.3`

```txt
* 4c4eeec 2026-04-21 Fix bullet style detection description in README and removed duplicate line about commands.
* 737e0af 2026-04-21 test(toc): expand bullet workflow regressions
* 76c01b7 2026-04-20 feat(toc): auto-detect unordered list bullets
* eedc98a 2026-04-20 feat(parser): support mdtoc off/on exclusions
* 70d34d3 2026-04-20 Fix capitalization in README.md
* 3cd401e 2026-04-20 Add note about handling repeated headings
```

## <a id='v0.1.2-changes'></a>v0.1.2 Changes (2026-04-20)

### <a id='v0.1.2-overview'></a>v0.1.2 Overview

* CLI capabilities expanded:
  * `regen` was added as an explicit command for rebuilding the generated state from persisted container config
  * `regen` now restores the generated state correctly even after `strip`
  * `mdtoc --verbose` now shows the long root help
  * `mdtoc <command> -v` now shows the long help for the selected command
* Test coverage and workflow safety improved:
  * new regression tests cover `generate`, `strip`, `regen`, and `check` as real command sequences
  * file-based CLI workflow tests now run against an in-memory filesystem to catch state-transition regressions
* README and project metadata were refined:
  * the README now documents `regen`, the new help behavior, and the persisted-config semantics more clearly
  * the README hero section, collapsible blocks, and usage examples were polished further
  * the README now highlights safe handling of fenced code blocks more prominently
  * a Coveralls coverage badge was added
* Project infrastructure and docs were completed:
  * a dedicated GitHub Actions coverage workflow now uploads Go coverage to Coveralls
  * an MIT license file was added
  * GitHub Pages rendering for `docs/` Markdown pages was stabilized
  * spec and comparison docs were normalized further for Markdown list formatting and links
  * `AGENTS.md` now requires reviewing and updating `CHANGELOG.md` before every push when relevant

### <a id='v0.1.2-git-log'></a>v0.1.2 Git Log

Used git range: `v0.1.1..v0.1.2`

```txt
* 3ca1ed6 2026-04-20 feat(cli): add regen workflows and verbose command help
* e6cdeea 2026-04-20 docs(readme): clarify generate vs stored config
* 6517855 2026-04-20 Enhance README formatting and content details
* ea7da43 2026-04-19 docs: tighten changelog-before-push rule
* 09973d8 2026-04-19 docs(readme): refresh mascot asset and intro
* ec73c52 2026-04-19 docs: fix pages rendering and update push guidance
* 01e9e1b 2026-04-19 Update markdown replacement for German tools comparison
* 1cd6d2f 2026-04-19 docs(changelog): update unreleased notes
* a726d95 2026-04-19 docs(readme): add hero image and collapsible toc
* 48db36f 2026-04-18 Update link for tools comparison in README
* d3b9b65 2026-04-18 Changed list elements marker from dash - to start *.
* 23aeb4e 2026-04-18 docs: remove AI log
* b3a2453 2026-04-18 docs(license): add MIT license
* ca51634 2026-04-18 ci(coverage): add coveralls workflow
* d0d4bc5 2026-04-18 docs(readme): add coverage badge
```

## <a id='v0.1.1-changes'></a>v0.1.1 Changes (2026-04-18)

### <a id='v0.1.1-overview'></a>v0.1.1 Overview

* CLI usability improved for interactive use:
  * `generate`, `strip`, and `check` now fail fast when no `--file` is given and no input is piped via `stdin`
  * this resolves confusing blocking behavior described in [#4](https://github.com/rokath/mdtoc/issues/4)
* Test coverage and regression protection were expanded substantially:
  * overall statement coverage was raised above 90%
  * `cmd/mdtoc` is now test-covered
  * additional parser, config, CLI, process, and helper branches are verified directly
* Code and test documentation were normalized:
  * missing comments were added for exported and non-exported functions, structs, helper functions, and test functions
* README and project docs were refined:
  * badges were refreshed and aligned to `mdtoc`
  * the README now doubles as a nested ToC example and usage demo
  * comparison docs were renamed from `replacement-tools-comparison` to `tools-comparison`
  * specification docs were normalized for Markdown list spacing and marker consistency
  * an initial project changelog was added
* CI compatibility was updated:
  * the GoReleaser workflow now uses `goreleaser/goreleaser-action@v7`
  * this avoids the Node 20 deprecation warning on GitHub Actions runners

### <a id='v0.1.1-git-log'></a>v0.1.1 Git Log

Used git range: `v0.1.0..v0.1.1`

```txt
* 4623bb6 2026-04-18 ci(goreleaser): use goreleaser-action v7
* 28e1c85 2026-04-18 docs(spec): normalize list spacing and markers
* 33995a8 2026-04-18 docs(changelog): add initial changelog
* 8b39226 2026-04-18 test: raise coverage and document helpers
* ec07245 2026-04-18 feat(cli): fail fast on missing interactive input
* b4d12c8 2026-04-18 docs(readme): refresh badges and comparison docs
* 937d9cb 2026-04-18 Fix mdtoc command examples in README.md
* 8950547 2026-04-18 docs(readme): shorten usage and scope
* f5a60b4 2026-04-18 docs(readme): restructure README as usage example
* 53dbe8c 2026-04-18 Example added
* 2a66916 2026-04-18 Fix link typo and add usage examples in README
* 76c6d5e 2026-04-18 State chapter added
* 2e7c06e 2026-04-18 docs: translate german markdown references
* 184d4ec 2026-04-18 ci: update goreleaser workflow
```

## <a id='v0.1.0-changes'></a>v0.1.0 Changes (2026-04-18)

### <a id='v0.1.0-overview'></a>v0.1.0 Overview

* First tagged release of `mdtoc`
* Core functionality introduced:
  * deterministic generation of a managed Markdown ToC container
  * stable heading numbering
  * stable anchors derived from the semantic heading title
  * `generate`, `strip`, `strip --raw`, and `check`
* Initial repository and delivery setup:
  * GitHub Pages configuration
  * GoReleaser setup for release artifacts
  * README and specification docs in English and German
* Early issues were addressed before the first tag:
  * fixes for issues 1, 2, and 3

### <a id='v0.1.0-git-log'></a>v0.1.0 Git Log

Used git range: repository start..`v0.1.0`

```txt
* 03dbf86 2026-04-16 Initial commit
* 51f1a67 2026-04-16 README.md, mdtoc-spec.md initial update
* 49a2f64 2026-04-16 Compare list added
* 5d7d6b3 2026-04-16 mdtoc-spec fiinalized (german) and translated into English
* 3c0e753 2026-04-17 AI generated code added
* b05584b 2026-04-17 fix: resolve issues 1 2 3
* 5201e05 2026-04-17 build: add pages and goreleaser setup
* d6f96d0 2026-04-17 ci: update github pages workflow
* 19a368f 2026-04-18 ci: fix pages workflow conditions
```
