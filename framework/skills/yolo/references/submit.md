# Prepare and submit

Start with the verified diff, approved criteria, and latest check results. If the tree changed materially after verification, reopen verification. Follow the target repo's contribution and submission rules. Use existing authorized tracker and forge tooling only if needed; an unavailable tool or ambiguous destination is a blocker, not a reason to guess.

Prepare a concise handoff describing what changed and why, the source task, evidence, and any residual risk. For a PR or MR include the title, draft description, base and head branches, relevant before/after evidence, and any rollback concern. Do not include secrets, private records, or unrelated changes.

Include unresolved review findings under **Deferred items** in the PR or MR draft. Before any requested worktree cleanup, run `git status --porcelain -uall` and check for ignored plan or session files. List anything at risk and obtain explicit instructions for those files. Without a decision, leave the files and worktree intact.

Before acting, show the exact operation and destination:

- **Local handoff** (default): leave changes uncommitted for review.
- **Commit:** show the proposed message, branch, and included paths.
- **Push and open or update a PR/MR:** show which commit or changes will be pushed, the remote, head and base, whether a review request will be created or updated, and its draft content.

When available, use `ship` in `plan` mode to prepare a remote submission.
Apply its publishing steps only after approval and only to the exact verified
diff and approved destination. Return new blockers or changes to the relevant
YOLO checkpoint. Without `ship`, follow the preparation and approval steps here.

Ask for explicit approval covering the concrete action. A request during intake is not approval of the prepared submission. Verify scope before staging or pushing; do not include unrelated user edits or generated records. Never implicitly merge, deploy, force-push, delete work, or change a ticket's status. If a submission fails or only partly succeeds, report the actual state and identifiers. Record the result and leave YOLO on for the next task.

After publication, use `steward` when available for requested status checks
or an explicitly approved watch. A watch doesn't authorize fixes or further
submissions. Route any requested fix through YOLO's checkpoints.
