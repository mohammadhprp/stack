# Skill Catalog

A curated catalog of task-specific procedures for AI coding agents.

This catalog is framework-agnostic: each skill defines when to activate, a step-by-step workflow, and the engineering judgment expected of the agent.

See [UPSTREAM.md](UPSTREAM.md) for source pins, licenses, and refresh decisions.

## Available Skills

| Skill | Purpose | Best fit |
| --- | --- | --- |
| [adhd](./adhd/SKILL.md) | Shape output for ADHD readers: action first, numbered steps, restated state, no tangents. | Any task where the response must be immediately actionable without preamble or recap. |
| [agent-browser](./agent-browser/SKILL.md) | Automate browser and Electron workflows for navigation, testing, screenshots, and data extraction. | Website interaction, browser automation, exploratory testing, QA, and Electron desktop app workflows. |
| [backend-best-practices](./backend-best-practices/SKILL.md) | Consolidated backend engineering practices for API design, architecture, data, security, testing, observability, performance, debugging, and refactoring. | Any backend task that benefits from structured domain guidance across multiple backend disciplines. |
| [before-and-after](./before-and-after/SKILL.md) | Prepare screenshot and recording comparisons with native GitHub or GitLab attachments. | Local visual evidence or authorized PR/MR media publishing; see its PolyForm Shield license. |
| [changelog](./changelog/SKILL.md) | Create or update `CHANGELOG.md` entries. | Release notes and unreleased changes. |
| [code-review](./code-review/SKILL.md) | Review changes from eight angles, verify findings, and report them in the conversation. | Read-only change reviews. |
| [commit](./commit/SKILL.md) | Create atomic Git commits with conventional messages. | Committing reviewed changes. |
| [diagram-design](./diagram-design/SKILL.md) | Create 54 diagram types, including Git graphs, packet structures, and procedure charts, with semantic patterns, named profiles, source imports, and HTML/SVG/PNG/PDF output. | Architecture, data, process, and other diagrams that communicate more clearly than prose or tables. |
| [docs-writer](./docs-writer/SKILL.md) | Write, review, and edit documentation files with consistent structure, tone, and technical accuracy. | Creating docs, reviewing markdown files, writing READMEs, or updating `/docs` directories. |
| [docker](./docker/SKILL.md) | Dockerize projects and work across Dockerfiles, Compose, destructive-command safety, Docker Agent, and Docker Sandboxes. | Any Docker task: scaffolding, image builds, Compose wiring/debugging, agent config/run/serve/eval, or `sbx` lifecycle, environments, kits, policy, and credentials. |
| [find-skills](./find-skills/SKILL.md) | Discover, evaluate, and install skills from the open agent skills ecosystem. | Finding an installable skill for a specialized task or extending an agent's capabilities. |
| [find-docs](./find-docs/SKILL.md) | Retrieve current documentation, API references, and code examples for developer technologies through Context7. | Library-specific API, configuration, migration, setup, and debugging questions. |
| [founder](./founder/SKILL.md) | Business strategy, go-to-market and launch planning, product/competitor intelligence, PRDs, pricing, SOPs, and marketing, brand, outreach, and social copy. | Founder or small-business growth work: growth plans, launch and market entry, competitor analysis, PRDs, pricing tiers, campaigns, landing-page audits, ads, outreach, and LinkedIn/X posts. |
| [frontend-design](./frontend-design/SKILL.md) | Distinctive, intentional visual design for new UI or reshaping existing UI — aesthetic direction, typography, and choices that don't read as templated defaults. | Building new interfaces, reshaping existing UI, or escaping generic AI-generated design looks. |
| [go-best-practices](./go-best-practices/SKILL.md) | Apply idiomatic Go guidance for APIs, errors, concurrency, services, tests, and performance. | Writing, reviewing, debugging, or porting Go code. |
| [grill-with-docs](./grill-with-docs/SKILL.md) | Grill a plan against the code and docs, update the domain glossary as terms settle, and offer ADRs for consequential trade-offs. | Explicit, single-session design interviews before implementation. |
| [gh](./gh/SKILL.md) | Use the GitHub CLI to inspect and manage GitHub resources. | GitHub repositories, issues, pull requests, Actions, and releases. |
| [glab](./glab/SKILL.md) | Use the GitLab CLI (glab) to manage merge requests, issues, pipelines, and repositories from the command line. | Any project hosted on GitLab (SaaS or self-hosted). |
| [humanizer](./humanizer/SKILL.md) | Remove signs of AI-generated writing from text — inflated importance, promotional language, em dash overuse, rule of three, AI vocabulary, and filler phrases. | Editing or reviewing prose to make it sound more natural and human-written. |
| [jira-cli](./jira-cli/SKILL.md) | Use the Jira CLI (jira) to manage issues, sprints, epics, comments, transitions, and worklogs from the command line. | Any project using Jira (Cloud or self-hosted) for issue tracking. |
| [pull-request](./pull-request/SKILL.md) | Create or update GitHub pull requests (PRs). | GitHub contribution workflows. |
| [merge-request](./merge-request/SKILL.md) | Create GitLab merge requests (MRs). | GitLab contribution workflows. |
| [merge-risk](./merge-risk/SKILL.md) | Assess whether a proposed merge is risky. | Alignment, impact, verification, rollback cost, and production monitoring. |
| [resolve-merge-conflicts](./resolve-merge-conflicts/SKILL.md) | Inspect and resolve compact Git conflict hunks. | Conflicts during a merge, rebase, cherry-pick, or stash pop. |
| [review](./review/SKILL.md) | Perform comprehensive code quality reviews. | Diff reviews and production-readiness checks. |
| [release](./release/SKILL.md) | Prepare and tag semantic-versioned releases. | Release management. |
| [rust-best-practices](./rust-best-practices/SKILL.md) | Write, review, and port idiomatic Rust using BeautifulRust's guidance. | Rust development, code reviews, and migrations to Rust. |
| [laravel-best-practices](./laravel-best-practices/SKILL.md) | Apply Laravel framework and testing practices, with bundled package references for Boost, Echo, Octane, Scramble, and more. | Writing, reviewing, testing, or refactoring Laravel applications. |
| [law-of-business](./law-of-business/SKILL.md) | Pressure-test a business, product, plan, pivot, price, or fundraise against the 21 laws of business distilled from 442 startup post-mortems. | Deciding whether to build, diagnosing a struggling business, and pressure-testing a plan, pivot, price, go-to-market, or fundraise. |
| [perf-web-optimization](./perf-web-optimization/SKILL.md) | Optimize web performance: bundle size, images, caching, lazy loading, and overall page speed. | A slow site, large bundles, layout shifts, poor Time to Interactive, or low Lighthouse scores. |
| [new-feature](./new-feature/SKILL.md) | Isolate a repository change in an authorized Git worktree. | Starting a feature, fix, or documentation change. |
| [ponytail](./ponytail/SKILL.md) | Make the smallest complete change, review quality and complexity, and track deliberate shortcuts. | Coding with less unnecessary code; read-only change reviews, repository audits, debt ledgers, and upstream benchmark displays. |
| [security-audit](./security-audit/SKILL.md) | Review security boundaries with source-grounded evidence, independent validation, and structured reports. | Focused security questions or full codebase audits with bounded, sandboxed local validation. |
| [sentry](./sentry/SKILL.md) | Inspect issues and production errors with the Sentry CLI, retaining a read-only legacy API fallback. | Checking production errors, summarizing recent crashes, or pulling a production error report. |
| [ship](./ship/SKILL.md) | Preview or publish an agreed change using repository rules. | Preparing and publishing a merge request or pull request. |
| [show-me](./show-me/SKILL.md) | Help the user understand the current topic visually with concise diagrams, code-shape sketches, and focused HTML artifacts. | Explaining logic, control flow, UI structure, file responsibility, or data flow with the smallest useful visual. |
| [skill-creator](./skill-creator/SKILL.md) | Create new skills, modify and improve existing skills, and measure skill performance. | Designing new skills, optimizing existing skills, or running evals. |
| [spec](./spec/SKILL.md) | Plan assigned active-sprint Jira tasks and synchronize implementation briefs and sprint plans to Notion. | Personal sprint planning and repeatable Jira-to-Notion synchronization without changing Jira. |
| [stack-diagram](./stack-diagram/SKILL.md) | Create architecture diagrams with technology logos and grouped service flows. | Self-contained HTML, PNG, or React diagrams of technology stacks and infrastructure. |
| [steward](./steward/SKILL.md) | Inspect or watch CI and review feedback, or apply verified fixes locally. | Keeping an existing merge request or pull request ready for review. |
| [tdd](./tdd/SKILL.md) | Drive clear bug fixes with focused failing regression tests. | Explicit TDD and regression-test workflows. |
| [untangle-codebase](./untangle-codebase/SKILL.md) | Refactor structural coupling in a Laravel backend. | Untangling a Laravel backend or a specified area while preserving behavior. |
| [unslop](./unslop/SKILL.md) | Remove AI writing patterns and restore a natural human voice. | Editing prose to remove generic or artificial phrasing. |
| [walkthrough](./walkthrough/SKILL.md) | Explain PRs, MRs, and local changes in grouped Markdown and HTML reports with warnings, notices, and human decisions. | Human reviewers who need a categorized reading guide with related changes together. |
| [yolo](./yolo/SKILL.md) | Run a coding task from intake to submission with user approval at each phase. | Session-scoped, evidence-based delivery with records under `~/.stack/yolo/<project-slug>/<task-slug>/`. |

## How Skills Are Organized

Bundled third-party content retains its upstream license. In particular,
`before-and-after/LICENSE` contains PolyForm Shield terms, including a non-compete
restriction; review them before redistribution. Stack's MIT license does not
replace the licenses of embedded skills.

The `walkthrough` skill saves its JSON, Markdown, and styled HTML under
`~/.stack/<project-name>/walkthrough/` by default. Its bundled scripts validate
content and render both reports consistently; explicit user destinations are
supported, and overwriting existing reports requires approval and `--force`.

Each skill entry follows this structure:

```text
skills/<skill-name>/
├── SKILL.md       # Full skill definition: triggers, workflow, standards references (Required)
├── examples.md    # Example output showing expected format (Required)
├── references/    # Docs loaded into context as needed (Optional)
│   └── schemas.md
└── scripts/      # Executable code (bash/node/python) for deterministic/repetitive tasks (Optional)
    └── validate.sh
```

## How to Choose a Skill

Use the skill table above to find the entry closest to the task at hand. Skills are activated based on the `description` field in their frontmatter, which defines when an AI agent should load them.

Before activating a skill, check:

- **Fit**: does the skill's purpose match the current task?
- **Scope**: some skills are general, others are narrow (Laravel Best Practices).
- **Combination**: complex tasks may need multiple skills (e.g., API Design + Security + Testing).
- **Sequence**: some skills are best used in order (e.g., Architecture Review before Database Design).

## How to Contribute a New Skill

1. Create `skills/<skill-name>/` with `SKILL.md` and `examples.md`.
2. The `name` in the frontmatter must be **kebab-case** and match the directory name (e.g., `name: my-skill` for `skills/my-skill/`).
3. Write a clear `description` in the frontmatter — this determines when agents activate the skill.
4. Define when to activate, a step-by-step workflow, standards references, and expected outcomes.
5. Add 3+ realistic examples in `examples.md` showing good agent behavior.
6. Add the skill to the table in this README.

## Related Repository Areas

- [`mcps/`](../mcps/) contains the MCP (Model Context Protocol) server catalog.
