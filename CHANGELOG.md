# Changelog

Notable changes to `stack` are recorded here.

## [Unreleased]

## [v0.3.3] - 2026-12-18

### Added

- Added `clean-up` to remove redundant tests, duplicate logic, and unnecessary comments while preserving behavior. It includes three evaluation scenarios.

### Changed

- Updated Diagram Design to 2.6.262 with a problem investigation example and validator, improved SVG sizing, and better PlantUML extraction. Stack Diagram now covers routing multiple edges into the same side of a node.
- Updated Ponytail to 5.4.0 with boundary checks during reviews. `find-skills` now focuses on requests for installable skills.
- Refined Laravel guidance for factories, Passport, and Media Library, and Rust guidance for error handling in `main` and reviewing documented behavior.
- Added checks for unrealistic mocks to `tdd` and `yolo`. `yolo` also preserves worktree files and reports deferred findings.

## [v0.3.2] - 2026-12-11

### Added

- Added `code-review` for read-only reviews, `ship` for previewing and publishing approved changes, and `steward` for checking CI and review feedback.

### Changed

- Updated Diagram Design to 2.6.232 with interactive architecture and data-flow maps, three style presets, and Mermaid class, Sankey, and Git graph imports.
- Refreshed Docker Agent and Sandbox guidance, added Tencent Cloud and Alibaba Cloud icons to Stack Diagram, and clarified the interview and glossary workflow in `grill-with-docs`.
- Connected `yolo` to the new review and delivery workflows while retaining its approval checkpoints.

### Removed

- Removed `humanizer`, `new-feature`, `review`, `show-me`, `spec`, `untangle-codebase`, and `walkthrough` from the bundled catalog.

## [v0.3.1] - 2026-12-03

### Changed

- Updated Diagram Design to 2.6.192 with packet structures, procedure charts, better Mermaid imports and layout checks, and local issue drafting.
- Refreshed Docker credential and verification guidance and Laravel Boost guidance for projects without a frontend manifest or a conventional feature-test directory.
- Centralized bundled skill source pins, adaptation notes, and license references in `framework/skills/UPSTREAM.md`. Standalone notices still ship with the relevant skills and assets.
- Refined skill activation and Git workflow guidance, including staging selected changes, summarizing commits without rewriting history, and verifying release tags.
- Updated Skill Creator's benchmark, trigger optimization, and packaging instructions and changed its viewer, packager, and validator.

### Fixed

- Added no-JavaScript stylesheet fallbacks and prevented duplicate deferred script initialization in the web performance examples.

- Skill Creator escapes eval viewer text, rejects blank required metadata, and protects skill archives from overwrites and external symlinks.

## [v0.3.0] - 2026-12-02

### Changed

- The interactive setup, `stack doctor`, and `stack install --prune` now discover installed skills and MCP servers from project files. Existing `.stack-lock.json` files are ignored and can be deleted.
- Content that differs from the current catalog is preserved unless you pass `--force`. This includes older catalog versions and local edits.

## [v0.2.1] - 2026-11-30

### Changed

- Updated `laravel-best-practices` as one installable skill with bundled guidance for Boost, testing, Echo, Octane, Scramble, and Activitylog. Refreshed Scout guidance for semantic and hybrid search.
- Updated Diagram Design to 2.6.181 with Git graph examples, PDF export, and improved Mermaid extraction.

### Fixed

- Updated `find-docs` to pass the project's version or version range to Context7 with `--tag`.

## [v0.2.0] - 2026-11-19

### Added

- Added `yolo`, an approval-gated session mode for taking a coding task from intake to verified submission, with task records under `~/.stack/yolo/`.

### Changed

- Refreshed source-backed skills, including Humanizer 4.0.0, Diagram Design 2.6.168 with PlantUML import, and Stack Diagram with more official icon sets. Retained Stack's install paths, review safeguards, and local-only delivery defaults.
- Replaced `grilling` with `grill-with-docs`, bundling its interview and domain-modeling workflows as references rather than separate skills.

## [v0.1.10] - 2026-11-18

### Added

- Added `find-docs` for retrieving current library documentation and code examples through Context7.

### Removed

- Removed the `architect`, `arena`, `bro`, `how`, `implement`, and `why` skills from the embedded catalog.

## [v0.1.9] - 2026-11-12

### Added

- Added `merge-risk` for assessing pull request merge risk and `resolve-merge-conflicts` with a compact conflict-context helper.
- Added `untangle-codebase` for reducing coupling and complexity in a codebase.

## [v0.1.8] - 2026-11-03

### Added

- Added `stack-diagram` for architecture diagrams with bundled fonts, icons, HTML generation, and optional PNG export.
- Added regression coverage for media path containment, report preservation, sensitive error output, viewer HTML escaping, and skill packaging.

### Fixed

- Corrected commands, resource paths, tool assumptions, and conflicting instructions across 27 bundled skills.
- Preserved preparation-only intent and existing authorization in commit, pull request, merge request, and release workflows; resolved target branches instead of hardcoding them.
- Prevented unintended report and archive overwrites, external media and package symlink inclusion, and script injection in the skill evaluation viewer.
- Removed sensitive response bodies and query details from Sentry errors and credential-printing troubleshooting instructions.

## [v0.1.7] - 2026-10-31

### Added

- Added `go-best-practices` with guidance for Go development, project structure, concurrency, services, testing, and performance.
- Added `rust-best-practices`, combining BeautifulRust's writing, review, and porting guidance.

### Fixed

- Removed language statistics.

## [v0.1.6] - 2026-10-23

### Added

- Added GitLab CLI (`glab`) support alongside GitHub CLI (`gh`) in the `before-and-after` and `new-feature` skills.
- Added `security-audit` with source-first investigation, independent validation, structured findings, and coverage tracking.
- Added Diagram Design 2.6 resources for 45 visual types, semantic patterns, named profiles, diagram imports, SVG export, optional PNG export, and offline validation.

### Changed

- Refreshed Ponytail and 13 additional skills from pinned upstream revisions, preserving Stack's installed-relative paths, local additions, and safety rules.
- Updated Humanizer to 3.1.0 and expanded documentation, frontend design, architecture, and investigation guidance.
- Migrated `before-and-after` to agent-browser capture, local media formatting, and authorized native GitHub/GitLab attachments.
- Switched Sentry's default workflow to the read-only `sentry` CLI while retaining the legacy API fallback.

### Fixed

- Preserved surrounding PR description bytes when replacing a before-and-after media block.
- Replaced hard-coded model aliases and harness-specific delegation assumptions with host-native capabilities and verified model selections.

### Removed

- Removed `security-best-practices` in favor of `security-audit`.
- Removed the obsolete public third-party screenshot upload adapters.

### Licensing

- Retained upstream license notices. The refreshed `before-and-after` component uses PolyForm Shield 1.0.0, including a non-compete restriction; Stack's MIT license does not replace these terms.

## [v0.1.5] - 2026-10-19

### Added

- Added `spec` for planning assigned Jira sprint tasks and synchronizing briefs to Notion, and `implement` for building linked Notion tasks on dedicated Git branches with verification.

### Removed

- Removed the `taste`, `tlc-spec-driven`, `improve`, and `effective-html` skills from the embedded catalog.

## [v0.1.4] - 2026-10-13

### Added

- Add a walkthrough skill that generates grouped Markdown and HTML reports for PRs, MRs, and local changes.
