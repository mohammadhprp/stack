---
name: ship
description: Review and publish an agreed Git change as a merge request or pull request. Use only for an explicit ship request.
disable-model-invocation: true
---

# Ship a change

Discover the repository's contribution rules and remote before choosing a
branch or destination. Use the `pull-request` or `merge-request` skill for
the matching host when available. Stop if the destination or required
tooling cannot be verified.

- `plan`: show what would ship and where without editing, committing, or pushing.
- No argument: review and publish the agreed change. An explicit request to
  ship authorizes the required commits, push, and request creation for that
  scope. A request to prepare a submission does not.
- `--watch`: publish and hand the resulting request to `steward`, if available.
- `watch` or `stop`: delegate to `steward` without reviewing or publishing.

## Review and publish

Use the following steps for the verified project and change:

1. Identify the source remote and branch, exact change scope, and any open
   request for the branch. Keep an existing request's target. For a new one,
   use the requested target, repository guidance, or the remote's default
   branch. Ask if the target or intended changes remain unclear. Report when
   there's nothing to publish.
2. Review the intended diff with `code-review` when available. Otherwise,
   verify changed behavior against callers, tests, and repository rules. Fix
   verified blockers within scope only when authorized and run the project's
   relevant checks. Stop if a blocker or required check remains unresolved.
   Under YOLO, return a new blocker or changed plan for approval instead of
   editing or publishing a different change.
3. Use a source branch allowed by the repository. Never push directly to the
   default branch or the request's target branch. Commit only agreed changes
   using the repository's conventions. Check staged changes and outgoing
   commits for secrets and unrelated work.
4. Verify the destination and current remote head before a normal push.
   Stop if history diverged or the open request belongs to someone else.
   Recheck for an existing request after pushing; create one only when
   missing and preserve existing metadata unless the user approved an update.
5. Report the resulting URL, commits, verification, and remaining work.
   Leave approval, auto-merge settings, and merging to the user.
