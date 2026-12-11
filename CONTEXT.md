# CONTEXT.md

`stack` installs **skills** and **MCP servers** into a project for one or more
coding-agent harnesses. It is a Go rewrite and multi-harness successor to the
OpenCode-only `system-prompt` CLI. Only skills and MCPs are supported — agents,
commands, plugins, styles, modes, standards, templates, and memory are
intentionally out of scope.

## Supported harnesses (v1)

| Harness  | Skills | MCP config                                            | Skills path            |
|----------|--------|-------------------------------------------------------|------------------------|
| opencode | yes    | `opencode.json` → `mcp`                               | `.opencode/skills/`    |
| claude   | yes    | `.mcp.json` → `mcpServers`                            | `.claude/skills/`      |
| codex    | yes    | `.codex/config.toml` → `[mcp_servers.<name>]`         | `.agents/skills/`      |
| cursor   | yes    | `.cursor/mcp.json` → `mcpServers`                     | `.agents/skills/`      |
| gemini   | yes    | `.gemini/settings.json` → `mcpServers`                | `.gemini/skills/`      |
| windsurf | yes    | — (user-level only)                                   | `.windsurf/skills/`    |
| amp      | yes    | `.amp/settings.json` → `amp.mcpServers`               | `.agents/skills/`      |

Every current harness supports skills. When a future adapter reports
`SupportsSkills` false, skills are skipped for it with a warning rather than
translated. `amp`, `codex`, and `cursor` all read `.agents/skills/`, so selecting
them together installs a single copy of each skill.

Windsurf's MCP config is user-level only
(`~/.codeium/windsurf/mcp_config.json`); it has no project-level file, so
`stack` plans no Windsurf MCP config and warns instead of writing one. Windsurf
skills are project-level (`.windsurf/skills/`).

**Always verify a harness's current on-disk format against its official docs
before implementing or changing an adapter.** Formats drift.

## Project structure

- `main.go` — entry point; builds the cobra root command.
- `cmd/` — cobra commands: `root`, `install`, `list`, `doctor`, `version`.
- `internal/models/` — domain types, one file per topic: `skill.go` (`Skill`),
  `mcp.go` (`MCPSpec`, `MCP`), `harness.go` (`Harness`).
- `internal/config/` — harness-agnostic config-file I/O: `json.go`
  (`MergeJSONSection`), `toml.go` (`MergeTOMLTable`). It knows paths and
  sections, never harnesses.
- `internal/harness/` — the adapter interface, the registry, and one file per
  harness (`opencode.go`, `claude.go`, `codex.go`, `cursor.go`); each adapter
  renders its entries and delegates the file merge to `internal/config`.
- `internal/install/` — catalog loading, on-disk discovery, and the
  plan → diff → apply engine.
- `internal/tui/` — bubbletea wizard used by bare `stack`.
- `tests/` — **every Go test lives here**, mirroring the source tree
  (`tests/internal/harness/opencode_test.go`, `tests/cmd/install_test.go`).
- `framework/skills/<id>/SKILL.md` — skill content (frontmatter + body).
- `framework/mcps/<id>/spec.json` — MCP content. **Minimal by design:** one
  canonical JSON file per MCP, no README/install/troubleshooting markdown and no
  per-harness config directory. If richer docs are ever needed, they belong
  outside the shipped content.
- `install.sh` — curl-able installer that fetches the latest GitHub Release.
- `.goreleaser.yaml` — cross-platform release build.
- `.github/workflows/` — CI and release workflows.

## Embedded content

The `spec` skill plans the user's assigned active-sprint Jira tasks and synchronizes
managed briefs and sprint plans to Notion through `jira` and `ntn`. Its references
document environment-only project mappings and CLI usage; sync state tracks
identities and last-written values to preserve manual edits. Jira stays read-only.

The `walkthrough` skill produces `walkthrough.json`, `walkthrough.md`, and self-contained
`walkthrough.html` under `~/.stack/<project-name>/walkthrough/` for human review
of PRs, MRs, or local changes. The project name is the Git root basename, falling
back to the working directory basename outside Git; explicit output paths are supported.
Its bundled validator checks the content standard and changed-file coverage;
the renderer generates matching Markdown and responsive, themed HTML from that
JSON, escaping input and refusing existing outputs without `--force`. It groups related
implementation, tests, config, and docs by purpose, categorizes each group, and
uses plain-text Warning, Notice, and Human decision labels without emoji. It
delivers all sections at once, does not publish or issue an approval verdict,
and remains separate from the findings-oriented `review` skill.

The `security-audit` skill provides focused security guidance and a six-phase,
source-first audit workflow with independently verified findings and coverage
tracking. Its guides and schema live in `references/`, its dependency-free Node.js
validators in `scripts/`, and its reports default to
`~/.stack/<project-name>/security-audit/run-<N>/`. Target execution requires an
OS-enforced sandbox; unavailable execution or verification capabilities must be
reported rather than bypassed. It replaces `security-best-practices` in the catalog.

The `grill-with-docs` skill replaces `grilling`: it checks plans against the
codebase, updates `GLOSSARY.md` as terms settle, and offers ADRs for decisions
that are hard to reverse, surprising without context, and real trade-offs. Its
interview and domain-modeling workflows ship as references, not separate skills.

The `yolo` skill is an explicit on/off session mode for coding tasks. Every
phase ends at a user approval checkpoint, including a separate approval for
the exact submission action. Its records live under
`~/.stack/yolo/<project-slug>/<task-slug>/`; upstream workflows ship as references.
When installed, `code-review`, `ship`, and `steward` support verification,
approved publication, and requested status checks or watches. Each workflow
uses the consuming repository's rules and available tools.

`framework/skills/UPSTREAM.md` records source pins, licenses, and refresh decisions
for bundled skills. Local additions
and safety rules remain: host-native delegation uses discovered model IDs,
diagram branding stays outside the installation, GitLab evidence is supported,
and Sentry remains read-only by default. Humanizer is 4.0.0; Diagram Design is
2.6.192 with 54 types, updated extraction and layout checks, and local issue drafting. The media
formatter preserves bytes outside its marked block. Its upstream PolyForm Shield
license must be reviewed before release; embedded content is not uniformly MIT.

`framework/` stays at the repository root as the editable content root.
`go:embed` patterns cannot use `..`, so the embed lives in the root package
(`main.go`: `//go:embed all:framework`) and the resulting `fs.FS`, sub-rooted at
`framework/`, is passed down to `internal/install`. Mirrored tests load the same
tree with `os.DirFS("../../../framework")`.

## Harness adapter contract

Every adapter implements one interface: identity (`ID`, `Name`), capability
(`SupportsSkills`), and planning/writing of skills and MCP entries for a target
directory. Adapters must merge into existing config files without dropping
unrelated keys, and must be idempotent.

## MCP canonical spec

Each MCP is exactly one file: `framework/mcps/<dir>/spec.json`, where `<dir>` is
the catalog item id. `spec.id` is the MCP **server key** written into harness
configs (it can differ from the directory name, e.g. `playwright-mcp/` →
`playwright`).

```json
{
  "id": "playwright",
  "name": "Playwright MCP",
  "description": "Cross-browser automation with accessibility snapshots",
  "type": "local",
  "command": ["npx", "@playwright/mcp@latest"],
  "env": {},
  "url": null,
  "headers": {}
}
```

Adapters render this into their harness's format. `type` is `local` (uses
`command`/`env`) or `remote` (uses `url`/`headers`). `name` and `description`
are for `stack list` and the TUI. Keep this file the single source of MCP data.

## Testing

All Go tests live under `tests/`, mirroring the source tree:

- `internal/harness/opencode.go` → `tests/internal/harness/opencode_test.go`
- `cmd/install.go` → `tests/cmd/install_test.go`

Rules:

- No `_test.go` files inside `internal/` or `cmd/`; tests never sit beside the
  code they exercise.
- Test files are **external test packages** (for example `package harness_test`)
  and import the real package by its module path. They can only use exported
  identifiers; design the packages with exported seams where tests need them.
- Fixtures and `testdata/` are mirrored under `tests/` too.
- `go test ./...` must discover and run the whole mirrored suite.
- Coverage of the real packages needs `-coverpkg` (the mirrored test packages
  measure themselves otherwise).

Catalog tests compare loaded IDs against the framework directories rather than
hard-coded counts, with in-memory fixtures covering malformed content and metadata
normalization. CLI tests check every listed entry and verify invalid selections
write nothing. Install safety tests assert that conflicts preserve user edits
and that unsupported harnesses never call the skill planner.

## Installed item discovery

Stack discovers installed catalog skills and MCPs from the project itself.
Skills are recognized by their expected files; MCPs by their server keys in
the harness config. The TUI prefills from this inventory, and `stack doctor`
compares it with the current catalog. Doctor can report missing files within
a detected skill; it cannot report entries that have disappeared entirely.
Shared skill paths are visible to every harness that reads them. Stack does
not read or write `.stack-lock.json`; existing copies can be removed manually.

An install fills in missing files and entries, but updating a skill file or
MCP entry that differs from the current catalog requires `--force`. This
includes older catalog versions, which cannot be distinguished from local edits.

## Removal and pruning

The TUI prunes by default: its prefilled selection is the desired end state, so
deselecting a harness, skill, or MCP removes it on confirm, after the confirm
screen lists the removals. The CLI prunes only with `--prune`; without it the CLI
deletes nothing.

Removal only touches current catalog paths and server keys in the target.
A deselected skill with differing files is kept whole unless `--force`.
Shared `.agents/skills/` paths are kept while a selected harness still needs
them. MCP removal preserves unrelated config keys and other servers, keeps
differing entries unless forced, and can delete a config when nothing remains.
Empty directories are pruned up to the target root.

## Build & Test

`go test ./...` also runs the walkthrough scripts' Python standard-library
regression suite and the security-audit validators' Node.js regression suite under
`tests/framework/`; Python 3, Git, and Node.js 18+ must be available.
The media formatter and skill helpers have regression tests under `tests/framework/`,
including output preservation, path containment, error privacy, and HTML escaping.
Packaging tests require PyYAML and skip when it is unavailable; run them explicitly
with `uv run --no-project --with pyyaml python -B tests/framework/skill_helpers_test.py`.
Diagram helpers are exercised manually; Go tests cover catalog installation and
resource paths. PNG and PDF export additionally require
Playwright/Chromium, but the required offline suite does not install or use it.

- `go build ./...`
- `go test ./...`
- `go vet ./...`
- `gofmt -l .` (must print nothing)

## Distribution

No npm. Releases are `stack_<os>_<arch>.tar.gz` plus `checksums.txt` attached to
a GitHub Release. `install.sh` detects OS/arch, downloads the latest release,
verifies the checksum, and installs the binary to `~/.local/bin` by default.

Release process: tag `vX.Y.Z`, push the tag, the release workflow runs
goreleaser, then the tag's assets become installable via
`https://github.com/mohammadhprp/stack/releases/latest/download/install.sh`.

`v0.1.5` (2026-10-19) adds the `spec` and `implement` skills and removes
`taste`, `tlc-spec-driven`, `improve`, and `effective-html` from the catalog.

## Engineering conduct

1. Safety before speed — never overwrite a user-modified file without `--force`.
2. Verify formats from docs before coding an adapter.
3. Prefer simplicity — minimal dependencies, no speculative abstraction.
4. Verify before concluding — run the real command and capture output.
5. Small, reversible changes.
6. **Comments are the exception, not the norm.** Write no comments by default.
   Keep one only when it records a non-obvious constraint or *why* the code is
   shaped that way; never restate code or document obvious fields, methods, or
   exported identifiers. No narration or section-divider comments.
