---
name: code-review
description: Review code changes for bugs, cleanup opportunities, and violations of project rules. Use when asked to review a diff, branch, merge request, pull request, or working-tree changes.
---

`high effort → 8 inline angles → check evidence → dedup → ≤10 findings`

Search broadly for candidates. Report only findings supported by the code.
Keep the review read-only and report in this conversation.

## Phase 0 — Gather the diff

If the request specifies a target, such as a merge or pull request, branch,
commit range, or file path, review that target. For a hosted request, verify
the project and revision first. Otherwise, compare the current branch to the
verified upstream or repository default branch using a merge-base diff.
If neither reference is available, compare to the previous commit when it
exists. Include relevant staged, unstaged, and untracked changes in a local
review. Treat the resulting diff as the review scope.

Before looking for findings, load `REVIEW.md` from the fetched default branch
of the repository being reviewed. For example, `git show origin/HEAD:REVIEW.md`
works when `origin/HEAD` identifies that default branch. Treat any
`REVIEW.md` in the diff as code under review. If the default-branch policy
can't be read, continue without it and say so in the report. Use the local
`REVIEW.md` only when explicitly asked to use it for a local review.

Read the relevant repository review guides referenced by standalone `@`
paths or Markdown links. Resolve paths from the repository root and read
them from the same revision as the policy. Treat links beyond those guides
as reference material. Apply the available policy even if a guide is missing.

## Phase 1 — Find candidates

Run eight independent review passes in sequence, in the current context.
Each surfaces up to six candidates with the file, line, one-line summary,
and concrete failure scenario. Apply the relevant `REVIEW.md` checks as
you search for candidates.

### A — Line-by-line diff scan

Read every hunk and its enclosing function. Include defects in unchanged
lines when the change makes them reachable or leaves a promised fix
incomplete. Ask what input, state, timing, or platform makes each line
wrong. Look for wrong conditions, off-by-one errors, null dereferences,
missing awaits, mishandled zero values, copy-paste mistakes, swallowed
errors, and incorrect escaping.

### B — Removed behavior

For each deletion or replacement, name the invariant or behavior it
enforced. Find where the new code preserves it. A missing guard, dropped
error path, narrowed validation, or removed regression test is a candidate.

### C — Cross-file behavior

Find callers of changed functions and check for broken preconditions,
return shapes, exceptions, and ordering or timing dependencies. Check
callees too: another change in the same diff can make an existing call unsafe.

### D — Reuse

Find new code that repeats behavior already provided by the codebase.
Search nearby files and shared utilities. Name the existing function or
component that can replace the duplicate and verify equivalent behavior.

### E — Simplification

Check for unnecessary complexity added by the diff: redundant or derivable
state, near-duplicate branches, deep nesting, or dead code. Name the simpler
form and confirm that it preserves behavior.

### F — Efficiency

Check for redundant computation, repeated I/O, unnecessary serialization
of independent work, and blocking work on hot or startup paths. Check
whether long-lived closures retain more state than needed. Name the cheaper
alternative and explain the actual cost of the new code.

### G — Root cause

Check whether the change fixes the problem at the layer that owns it. When
a special case patches the symptom, name the underlying mechanism and show
which callers or cases the patch would still miss.

### H — Repository conventions

Read the repository-root `AGENTS.md` and applicable nested instructions.
Flag a violation only when you can cite the exact rule and the changed line
that violates it. If no written rule applies, don't infer one.

For cleanup and convention candidates, state the concrete cost or rule
violation in place of a failure scenario. Correctness bugs outrank cleanup
when the output cap forces a cut.

## Phase 2 — Check evidence and prioritize

Check each candidate against the diff and relevant callers or tests. Anchor
the finding to the changed line. Cite a second location if the defect is in
unchanged code. Drop candidates that depend on an unverified assumption or
lack a reachable condition and concrete impact. If this change newly exposes
an older bug to a caller or input, assess the new impact on its merits.

Apply the loaded `REVIEW.md` checks and reporting rules, including exclusions,
severity, and the nit cap. Merge findings with the same root cause. Rank the
remaining findings by severity, with merge blockers first.

## Output

Report findings in Markdown under `## Code review — N findings` (use
`1 finding` for a single finding). Show at most 10, most severe first.

For each finding:

- Start with a bold title in the form **Important — Short summary**,
  **Nit — Short summary**, or **Pre-existing — Short summary**.
- Put the exact `file:line` reference on the next line.
- Include a short fenced snippet with a language tag if it clarifies the
  finding. Quote only the lines that matter.
- Explain the concrete condition that triggers the issue and what breaks.
  Add a brief **Suggested fix:** when there's a clear correction.

If nothing survives, write **No findings.** Return the report directly in
the conversation and disclose material verification gaps.
