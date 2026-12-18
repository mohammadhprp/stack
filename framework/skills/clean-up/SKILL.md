---
name: clean-up
description: Clean up source code without changing behavior. Use when asked to tidy a diff, simplify existing code, deduplicate logic, prune unused or redundant tests, or remove unnecessary comments. For review-only requests, report candidates without editing.
---

# Clean up

Start with the requested files and categories. If the user gives no scope, use
the current changes. If there's no clear target, ask. Read project rules and
inspect the diff first so you can preserve unrelated work.

Run the relevant tests before editing and record any failures. For a snippet,
trace representative inputs and edge cases. Keep changes small enough to
verify independently.

## Tests

For each proposed deletion, answer: **What bug would this test catch, and
which remaining test would catch it?**

- Compare setup, inputs, execution path, assertions, and side effects. Keep
  the clearest equivalent test. If only the setup repeats, preserve each
  distinct case and its failure message.
- For an obsolete test, verify that the contract was intentionally retired
  using project history, documentation, or the user's instructions. Check
  test discovery, CI filters, and fixture registration before declaring a
  test or helper unused. Runners often find tests without direct callers.
- Matching line coverage, a skip, flakiness, or a failing assertion alone
  proves nothing about redundancy. Keep uncertain cases and explain the gap.

For example, two checkout tests may both expect a 409. If one also verifies
that the card was never charged, preserve that assertion and its setup.

## Logic

Trace callers and compare defaults, boundary conditions, error handling,
and the order and number of side effects. Reuse an existing implementation
when it expresses the same rule. Otherwise extract a small local helper only
if it makes the callers easier to follow. Keep independent policies separate
even when their formulas happen to match today.

When changing logic and tests together, run the original tests against the
refactor before pruning them. This keeps the original checks available to
catch a mistake.

## Comments

Remove narration, obvious restatements, and demonstrably stale notes.
Preserve rationale, invariants, compatibility constraints, required API docs,
license notices, and tool directives. Check whether a comment affects builds,
linting, documentation, or test discovery before deleting it.

## Verify

Rerun the same checks, account for changes in the collected tests, and review
the final diff for unrelated edits. Undo your own changes that introduce
failures. If checks are blocked, propose unverified deletions without
applying them. Report what changed, the surviving coverage or retirement
evidence for each removed test, and which checks passed, failed, or could
not run. A clean target can stay unchanged.
