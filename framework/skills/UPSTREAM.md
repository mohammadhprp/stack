# Skill upstream sources

Use the pinned revisions below when comparing upstream changes. Standalone license notices ship with the relevant skills and assets; Stack's MIT license does not replace third-party terms.

| Skill | Pinned source | License | Stack adaptation |
| --- | --- | --- | --- |
| `adhd` | [Ayoub Ghriss's i-have-adhd](https://github.com/ayghri/i-have-adhd/blob/1ecea1993b7fce257ffbd686c070948b5e07eda6/skills/i-have-adhd/SKILL.md) | [MIT](adhd/LICENSE) | Uses the `/adhd` name and shows all relevant items when completeness matters. |
| `agent-browser` | [vercel-labs/agent-browser](https://github.com/vercel-labs/agent-browser/blob/25b5d76f2843bce7be6c59a56d3461b162ad4ac9/skills/agent-browser/SKILL.md) | [Apache-2.0](agent-browser/LICENSE) | The installed CLI provides its matching usage guides. |
| `before-and-after` | [vercel-labs/before-and-after](https://github.com/vercel-labs/before-and-after/tree/8306d34f459b6704e08e6adb5829fcddb0dc3557/skill) | [PolyForm Shield 1.0.0](before-and-after/LICENSE) | Installed-relative paths, output and publishing safeguards, GitLab support, and byte-preserving marked-block replacement. |
| `diagram-design` | [cathrynlavery/diagram-design 2.6.262](https://github.com/cathrynlavery/diagram-design/tree/f2013f5efdaedc65706aaf4fecedce7687c1223e/skills/diagram-design) | [MIT](diagram-design/LICENSE); see [icon licenses](#diagram-design-icons) | Keeps project branding outside the installation, packages standalone helpers, and requires explicit approval for issue searches and submission. |
| `docker` | [Docker's skill catalog](https://github.com/docker/skills/tree/8dda0341f9789928a2bc94d76b5fa822500ad830/skills) | [Apache-2.0](docker/LICENSE) | Groups workflows under one skill and retains v2 references for existing projects. |
| `docs-writer` | [google-gemini/gemini-cli](https://github.com/google-gemini/gemini-cli/blob/a713410aba5d594594e20d5c822e3aab8f822089/.gemini/skills/docs-writer/SKILL.md) | [Apache-2.0](docs-writer/LICENSE) | Generalizes paths, preserves project conventions, and puts audit artifacts outside the target by default. |
| `find-docs` | [Context7's find-docs](https://github.com/upstash/context7/blob/dd443f807fb8d4d54ed05ffde176b21c159530ae/skills/find-docs/SKILL.md) | [MIT](find-docs/LICENSE) | |
| `find-skills` | [Vercel's find-skills](https://github.com/vercel-labs/skills/blob/97dc068369c333513f644050f39315cb745d73d4/skills/find-skills/SKILL.md) | [MIT](find-skills/LICENSE) | Requires source inspection and defaults to project-local installation. |
| `founder` | [Ognjen Gatalo's founder-skills](https://github.com/ognjengt/founder-skills/tree/a45931cad934dc6243a68f905485467935a4ad9a/skills) | [MIT](founder/LICENSE) | Consolidates 15 workflows into one skill. |
| `frontend-design` | [anthropics/skills](https://github.com/anthropics/skills/blob/dbd4588f9e1033efb41dad4bef2f7947c8993d44/skills/frontend-design/SKILL.md) | [Apache-2.0](frontend-design/LICENSE.txt) | Retains local examples. |
| `go-best-practices` | [Research sources](#go-best-practices) | | Independently written synthesis; no source files or examples from those repositories are bundled. |
| `grill-with-docs` | Matt Pocock's [grill-with-docs](https://github.com/mattpocock/skills/blob/de544d8daf3a6da0c6e55fee8b0c136bef0b1b8e/skills/engineering/grill-with-docs/SKILL.md), [grilling](https://github.com/mattpocock/skills/blob/de544d8daf3a6da0c6e55fee8b0c136bef0b1b8e/skills/productivity/grilling/SKILL.md), and [domain-modeling](https://github.com/mattpocock/skills/tree/de544d8daf3a6da0c6e55fee8b0c136bef0b1b8e/skills/engineering/domain-modeling) | [MIT](grill-with-docs/LICENSE) | Bundles the interview and modeling workflows as references. |
| `laravel-best-practices` | [Laravel Boost and package-maintained sources](#laravel-best-practices) | [MIT](laravel-best-practices/LICENSE) | Keeps package guidance in plain Markdown references under one installable skill. |
| `law-of-business` | No verified external skill source | MIT | |
| `merge-risk` | [Matt Pocock's `pr` skill](https://github.com/mattpocock/skills/blob/e484a8095543718ced436b9b49a8160ed4554000/skills/engineering/pr/SKILL.md) | [Bundled MIT notice](merge-risk/LICENSE) | |
| `perf-web-optimization` | [Tech Leads Club agent skills](https://github.com/tech-leads-club/agent-skills/tree/e899fd33f93c6e1eefb8222cb1c737682e69adfc/packages/skills-catalog/skills/%28performance%29/perf-web-optimization) | [MIT](perf-web-optimization/LICENSE) | |
| `ponytail` | [DietrichGebert/ponytail 5.4.0](https://github.com/DietrichGebert/ponytail/tree/c01848810e995f356b91dfcf5d1d24fa8c5dda67) | [MIT](ponytail/LICENSE) | See [source mapping](#ponytail). |
| `resolve-merge-conflicts` | [Warp's common skills](https://github.com/warpdotdev/common-skills/tree/dd42246f13c5f41c8b88d478e403c8a989fe0d22/.agents/skills/resolve-merge-conflicts) | [MIT](resolve-merge-conflicts/LICENSE) | Keeps the helper path portable and requires authorization before discarding worktree edits. |
| `rust-best-practices` | [BeautifulRust](https://github.com/morganlinton/BeautifulRust/tree/355776404b0a115df476401f86e3cbe2bc9cd15d) | [MIT](rust-best-practices/LICENSE) | Distills five guides and documents how to reconcile their advice. |
| `sentry` | [openai/skills](https://github.com/openai/skills/blob/49f948faa9258a0c61caceaf225e179651397431/skills/.curated/sentry/SKILL.md) | [Apache-2.0](sentry/LICENSE.txt) | Retains token and PII safeguards and the legacy fallback, verifies target context, and excludes AI service jobs from the read-only default. |
| `skill-creator` | [anthropics/skills](https://github.com/anthropics/skills/tree/e4bb5d960d87126ff3b3a8af1a104b7db67560ba/skills/skill-creator) | [Apache-2.0](skill-creator/LICENSE.txt) | Retains portable commands and output safeguards. |
| `stack-diagram` | [caru-ini/stack-diagram](https://github.com/caru-ini/stack-diagram/tree/9d785ce2e5b232cfcefceef73ecc6c7b715254b1/skills/stack-diagram) | [MIT](stack-diagram/LICENSE); SIL OFL 1.1 fonts: [Geist](stack-diagram/assets/fonts/OFL-Geist.txt), [JetBrains Mono](stack-diagram/assets/fonts/OFL-JetBrainsMono.txt) | Omits the upstream public gallery upload and deletion helper. |
| `tdd` | [Matt Pocock's TDD workflow](https://github.com/mattpocock/skills/tree/349eb107553f051004ac8fb48323ba4e0e804193/skills/engineering/tdd) | | Focuses on bug fixes. |
| `unslop` | [pstack](https://github.com/backnotprop/pstack/blob/427e37b2903f8ab2c8c836b79af7c785c90f70d2/skills/unslop/SKILL.md), [Peter Yang's no-ai-slop](https://github.com/petergyang/no-ai-slop/tree/000650b156983f5159695b441477f4e63b25dc85) | [MIT](unslop/LICENSE) | Keeps fuller explanations and examples. Adds patterns 32–46, detect mode, and `references/eval.md` from no-ai-slop; pstack clarity rules 32–33 are 47–48 here. |
| `yolo` | See [source mapping](#yolo) | MIT notices: [Matt Pocock Skills](yolo/licenses/mattpocock-skills.txt), [Superpowers](yolo/licenses/superpowers.txt), [pstack](yolo/licenses/pstack.txt), [Ponytail](yolo/licenses/ponytail.txt) | Approval checkpoints and artifact rules take precedence; no automatic commits, external publishing, required subagents, plugin hooks, or task scripts. |

`before-and-after` is distributed under PolyForm Shield 1.0.0, which includes a non-compete restriction. Review those terms before redistribution or release.

### Diagram Design icons

- [Tabler Icons](https://github.com/tabler/tabler-icons) — MIT
- [Simple Icons](https://github.com/simple-icons/simple-icons) — CC0
- [Devicon](https://github.com/devicons/devicon) — MIT
- [log-z/logos](https://github.com/log-z/logos) — MIT

Brand logos retain their respective trademarks; the icon set is for documentation and illustrative use.

### Go best practices

The October 31, 2026 research reviewed [golang-base-practices-skills](https://github.com/cexll/golang-base-practices-skills/tree/26426d2b6ab9cb21d5cf5973a57a4406503573ee) and [practice-go](https://github.com/plutov/practice-go/tree/420c5bcce3067f90a5a906cc9896d408202800c4). Neither displayed a root license at review. Stack treats the former's tooling and architecture mandates as project choices and takes the latter's emphasis on specifications, edge cases, and comparable benchmarks without adopting exercise-specific rules. The [Go reference reading list](go-best-practices/references/sources.md) links to primary documentation.

### Laravel best practices

Stack adapts these MIT-licensed sources into plain Markdown without Boost's Blade renderer.

| Bundled guidance | Pinned upstream material |
| --- | --- |
| Laravel rules and testing best practices | [Laravel Boost's Laravel skills](https://github.com/laravel/boost/tree/b68ee072e8c0842b9d324787b81ac833d3cc9400/.ai/laravel/skill) |
| Boost project guidelines and convention discovery | [Boost's foundation](https://github.com/laravel/boost/blob/b68ee072e8c0842b9d324787b81ac833d3cc9400/.ai/foundation.blade.php) and [Boost guidelines and skills](https://github.com/laravel/boost/tree/b68ee072e8c0842b9d324787b81ac833d3cc9400/.ai/boost) |
| Pennant and Tailwind CSS | Boost's [Pennant](https://github.com/laravel/boost/tree/b68ee072e8c0842b9d324787b81ac833d3cc9400/.ai/pennant/skill) and [Tailwind CSS](https://github.com/laravel/boost/tree/b68ee072e8c0842b9d324787b81ac833d3cc9400/.ai/tailwindcss) skills |
| Broadcasting | [Laravel Echo's Boost skill](https://github.com/laravel/echo/blob/67a0cbeefe855893f2c0f759e5365f79fe88751b/packages/laravel-echo/resources/boost/skills/echo-development/SKILL.blade.php) |
| Octane | [Laravel Octane's Boost skill](https://github.com/laravel/octane/blob/0ad9c3d89d2a37b8f839f49c31a25f41a6f30f56/resources/boost/skills/octane-development/SKILL.md) |
| Scout, Pulse, Passport | [Scout](https://github.com/laravel/scout/tree/6f6560dbcda3ec99d9ba90bd6eebed5e0f16e363/resources/boost/skills), [Pulse](https://github.com/laravel/pulse/tree/33cc6fc68cd3052aa06227e88e8d933dd3d70a51/resources/boost/skills), and [Passport](https://github.com/laravel/passport/tree/59bb9b5b937d0ceacb3e9d69644c3ae1898314de/resources/boost/skills) |
| Scramble and troubleshooting | [Scramble's Boost skill](https://github.com/dedoc/scramble/tree/e698d00c77a620cf05200102695a0d4107be804d/resources/boost/skills/scramble-development) |
| Activity logging | [Spatie Activitylog's Boost skill](https://github.com/spatie/laravel-activitylog/blob/270e59960bbd347af5d509a030fd0c8701d0dbd2/resources/boost/skills/activitylog-development/SKILL.md) |
| Roles and permissions, Media Library, backups | [Permission](https://github.com/spatie/laravel-permission/tree/753b6fbda5ffcc52b861807991a205f6df2d0fbd/resources/boost/skills), [Media Library](https://github.com/spatie/laravel-medialibrary/tree/6b79e5d2ffa5ae50b422d1b6a53ea30e515504ab/resources/boost/skills), and [Backup](https://github.com/spatie/laravel-backup/tree/b177b4476871606828095f020b3b2b632cdcddcd/resources/boost/skills) |

### Ponytail

Stack bundles operation references rather than separate skills or a plugin. It uses installed-relative paths and target-project test conventions, keeps review and audit read-only, and leaves mode unchanged for one-shot operations. The optional `principle-*.md` files are local supplements. The gain card uses ASCII bars and links to the upstream benchmark; those figures are upstream results.

| Bundled file | Path in the pinned snapshot |
| --- | --- |
| `SKILL.md`, `references/ponytail-mode.md` | `skills/ponytail/SKILL.md` |
| `references/ponytail-rules.md` | `.agents/rules/ponytail.md` |
| `references/ponytail-review.md` | `skills/ponytail-review/SKILL.md` |
| `references/ponytail-audit.md` | `skills/ponytail-audit/SKILL.md` |
| `references/ponytail-debt.md` | `skills/ponytail-debt/SKILL.md` |
| `references/ponytail-gain.md` | `skills/ponytail-gain/SKILL.md`, `benchmarks/results/2026-10-07-agentic.md` |
| `references/ponytail-help.md` | `skills/ponytail-help/SKILL.md` |

### YOLO

| Bundled file | Pinned upstream material |
| --- | --- |
| Session mode in `SKILL.md` | Ponytail: [ponytail](https://github.com/DietrichGebert/ponytail/blob/c01848810e995f356b91dfcf5d1d24fa8c5dda67/skills/ponytail/SKILL.md) |
| `references/task-and-plan.md` | Matt Pocock: [implement](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/implement/SKILL.md); Superpowers: [writing-plans](https://github.com/obra/superpowers/blob/522986dabe61efd8bee711a6ffe30df679cf6195/skills/writing-plans/SKILL.md) |
| `references/implement-and-test.md` | Matt Pocock: [tdd](https://github.com/mattpocock/skills/blob/349eb107553f051004ac8fb48323ba4e0e804193/skills/engineering/tdd/SKILL.md); Superpowers: [test-driven-development](https://github.com/obra/superpowers/blob/522986dabe61efd8bee711a6ffe30df679cf6195/skills/test-driven-development/SKILL.md); pstack: [sequence verifiable units](https://github.com/cursor/plugins/blob/e58dd043600587dbaf58ba315e7f2b38373eeb43/pstack/skills/principle-sequence-verifiable-units/SKILL.md), [test behavior, not implementation](https://github.com/cursor/plugins/blob/e58dd043600587dbaf58ba315e7f2b38373eeb43/pstack/skills/principle-test-behavior-not-implementation/SKILL.md) |
| `references/diagnose.md` | Matt Pocock: [diagnosing-bugs](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/diagnosing-bugs/SKILL.md); pstack: [figure-it-out](https://github.com/cursor/plugins/blob/e58dd043600587dbaf58ba315e7f2b38373eeb43/pstack/skills/figure-it-out/SKILL.md) |
| `references/verify-and-review.md` | Superpowers: [verification-before-completion](https://github.com/obra/superpowers/blob/522986dabe61efd8bee711a6ffe30df679cf6195/skills/verification-before-completion/SKILL.md); Matt Pocock: [code-review](https://github.com/mattpocock/skills/blob/349eb107553f051004ac8fb48323ba4e0e804193/skills/engineering/code-review/SKILL.md); pstack: [blast-radius](https://github.com/cursor/plugins/blob/e58dd043600587dbaf58ba315e7f2b38373eeb43/pstack/skills/blast-radius/SKILL.md) |
| `references/submit.md` | Superpowers: [finishing-a-development-branch](https://github.com/obra/superpowers/blob/522986dabe61efd8bee711a6ffe30df679cf6195/skills/finishing-a-development-branch/SKILL.md); Matt Pocock: [pr](https://github.com/mattpocock/skills/blob/5863806dd4e15c63174bee4e7515a4256792ecfa/skills/engineering/pr/SKILL.md) |

## Upstream review — 2026-12-18

| Skill | Result |
| --- | --- |
| `diagram-design` | Updated to 2.6.262 with a problem-investigation example and validator, improved SVG sizing, PlantUML extraction, and layout checks. Kept the standalone helpers. |
| `find-skills` | Narrowed discovery to requests for installable skills. |
| `laravel-best-practices` | Updated factory guidance, Passport documentation lookup, and Media Library conversion copying. |
| `ponytail` | Updated to 5.4.0 with boundary checks in reviews. The separate task-to-PR skill and plugin hooks remain outside the bundle. |
| `rust-best-practices` | Updated `main` error handling and review guidance for documented behavior. |
| `stack-diagram` | Added spacing and routing rules for edges sharing a node face. |
| `tdd`, `yolo` | Added checks for unrealistic mocks. YOLO also preserves worktree files and reports deferred findings. Kept approval before submission and the earlier `implement` pin. |

## Upstream review — 2026-12-11

| Skill | Result |
| --- | --- |
| `diagram-design` | Updated to 2.6.232. Adds an interactive exploration template, three style presets, Mermaid class/Sankey/Git graph import, and improvements to extraction, export, and diagnostics. |
| `docker` | Updated Docker Agent safety and verification guidance and standalone `sbx` commands, credential handling, and kit review. Retained the v2 references. |
| `grill-with-docs` | Clarified the DDD meaning of bounded context and when the interview is complete. |
| `stack-diagram` | Added Tencent Cloud and Alibaba Cloud icon sources fetched on demand. |
| `yolo` | Verified that its review already includes relevant untracked files. Kept the earlier `implement` pin because Stack requires review and approval before submission. |

Other recorded skill and reference paths had no changes applicable to the bundle. Stack-authored workflows have no upstream release to import.

## Upstream review — 2026-12-03

| Skill | Result |
| --- | --- |
| `diagram-design` | Updated to 2.6.192. Added packet structures and procedure charts, improved Mermaid state imports and layout diagnostics, and bundled issue drafting with local-only previews and opt-in network actions. |
| `docker` | Updated guidance for supplying credentials and for verifying projects when helpers are unavailable. Kept the v2 sandbox references and did not add upstream plugin packaging or eval fixtures. |
| `laravel-best-practices` | Updated Laravel Boost's guidance to account for projects without a frontend manifest or a conventional feature-test directory. The checked companion package skill paths had no changes. |
| `yolo` | Matt Pocock's `implement` now commits before review. Kept Stack's review and submission checkpoints; the earlier pin still describes the material used. |
| `ponytail`, `rust-best-practices`, `unslop` | Newer revisions changed Ponytail hooks and plugin docs, BeautifulRust MCP and packaging, or pstack's agent configuration. The bundled workflows did not need those changes. |

No material changes were found for the other directly comparable skill paths. Go and Laravel have multiple reference sources rather than one upstream skill release.

## Upstream review — 2026-11-30

Reviewed all 42 bundled skills. The comparison uses the skill files and companion resources relevant to Stack, rather than treating every upstream repository change as a skill update.

| Skill | Source | Result |
| --- | --- | --- |
| `diagram-design` | [cathrynlavery/diagram-design](https://github.com/cathrynlavery/diagram-design/tree/795eec47fd376e5dda0b9e056a49520060cd2f13/skills/diagram-design) | Updated to 2.6.181 with Git graph examples, PDF export, and revised Mermaid extraction and geometry checks. |
| `find-docs` | [upstash/context7](https://github.com/upstash/context7/blob/dd443f807fb8d4d54ed05ffde176b21c159530ae/skills/find-docs/SKILL.md) | Updated version-specific lookups to `--tag`. |
| `founder` | [ognjengt/founder-skills](https://github.com/ognjengt/founder-skills/tree/a45931cad934dc6243a68f905485467935a4ad9a/skills) | Verified the 15 bundled workflows and their companion references; added the source and MIT license. |
| `grill-with-docs` | [mattpocock/skills](https://github.com/mattpocock/skills/tree/9d775f407fb793553675fbe2c12749c89263825d/skills/engineering/domain-modeling) | Updated the glossary format and handling of superseded ADRs; old records still follow project policy. |
| `laravel-best-practices` | [Laravel and package sources](#laravel-best-practices) | Kept one installable skill. Indexed Boost, testing, broadcasting, Octane, Scramble, and Activitylog references; refreshed Scout and version-sensitive guidance. |
| `skill-creator` | [anthropics/skills](https://github.com/anthropics/skills/tree/e4bb5d960d87126ff3b3a8af1a104b7db67560ba/skills/skill-creator) | Added a verified source pin; retained Stack's portable commands and output safeguards. |
| `stack-diagram` | [caru-ini/stack-diagram](https://github.com/caru-ini/stack-diagram/tree/1b375941783ff0b1503b91afa079cdf59a966523/skills/stack-diagram) | Added guidance for inspecting and rebuilding HTML with embedded fonts and icons. |

**No newer applicable content:** `adhd`, `agent-browser`, `before-and-after`, `docker`, `docs-writer`, `find-skills`, `frontend-design`, `go-best-practices`, `humanizer`, `merge-risk`, `perf-web-optimization`, `ponytail`, `resolve-merge-conflicts`, `rust-best-practices`, `sentry`, `show-me`, `tdd`, `unslop`, `untangle-codebase`, and `yolo`.

**No matching external skill source verified:** `backend-best-practices`, `changelog`, `commit`, `gh`, `glab`, `jira-cli`, `law-of-business`, `merge-request`, `new-feature`, `pull-request`, `release`, `review`, `security-audit`, `spec`, and `walkthrough`. A tool's own repository is not necessarily the source of Stack's workflow for that tool.
