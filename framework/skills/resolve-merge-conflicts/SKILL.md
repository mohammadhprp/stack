---
name: resolve-merge-conflicts
description: Resolve Git merge conflicts by extracting only unresolved paths, conflict hunks, and compact diffs instead of loading whole files into context. Use when a merge, rebase, cherry-pick, or stash pop stops on conflicts, when `git status` shows unmerged paths, or when files contain conflict markers.
---

# Resolve Merge Conflicts

## Overview

Resolve conflicts without opening full files unless the compact view is insufficient. Start with a summary, then inspect one conflicted file at a time.

## Workflow

Set `SKILL_DIR` to the directory containing this skill’s `SKILL.md` before running the commands below.

1. Start with a summary.

```bash
python3 "$SKILL_DIR"/scripts/extract_conflict_context.py
```

Use the summary to identify which files are unresolved, which index stages exist, and how many text hunks each file contains.

2. Drill into one file.

```bash
python3 "$SKILL_DIR"/scripts/extract_conflict_context.py --file path/to/file
```

Prefer this over reading the whole file. The script prints only nearby context, the `ours` / `base` / `theirs` sections for each hunk, and a compact unified diff between `ours` and `theirs`.

3. Resolve the file.

- Take one side wholesale only when appropriate and authorized, after checking for user edits that would be overwritten. `git checkout --ours -- path/to/file` and `git checkout --theirs -- path/to/file` discard the current worktree contents for that path.
- Otherwise edit the file directly and remove the conflict markers.
- Read more of the file only if the compact output is not enough to decide the correct merge.

4. Validate and stage the resolved paths.

- Inspect the resolution for leftover conflict markers and run targeted checks.
- Stage only resolved paths with `git add -- <path>`. For an intended deletion, stage the absent path the same way after verifying it should be removed.

5. Confirm the index is resolved.

```bash
git diff --name-only --diff-filter=U
git diff --cached --check
```

Continue the enclosing Git operation only when the user requested it.

## Commands

### Summary only

```bash
python3 "$SKILL_DIR"/scripts/extract_conflict_context.py
```

### Detailed view for one file

```bash
python3 "$SKILL_DIR"/scripts/extract_conflict_context.py --file path/to/file
```

### Detailed view for all conflicted files

```bash
python3 "$SKILL_DIR"/scripts/extract_conflict_context.py --all
```

### JSON output

```bash
python3 "$SKILL_DIR"/scripts/extract_conflict_context.py --file path/to/file --json
```

### Tune output size

```bash
python3 "$SKILL_DIR"/scripts/extract_conflict_context.py \
  --file path/to/file \
  --context 3 \
  --max-lines 60
```

## Notes

- Use the script before opening conflicted files directly.
- Resolve one file at a time to keep context small.
- Expect marker-based text conflicts and index-only conflicts such as add/add or modify/delete. The script summarizes both, and it falls back to index-stage previews when the worktree file has no conflict markers.
