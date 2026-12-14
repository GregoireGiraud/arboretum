---
name: arboretum
description: Use the arb CLI to select, reserve and operate Git worktrees in Arboretum projects, open previews or assess cleanup.
---

# Choose a checkout

Run from the target repository. Check `arb doctor`, `arb check --json` and
`arb advise`. If arb is missing, report that prerequisite. Never substitute
legacy Make worktree commands in a project that has adopted Arboretum.
For a legacy-only repository keep its existing workflow unless migration is requested.

Inspect branch, changes and local activity. Prefer a new Linked checkout when
the Primary is busy. Use `arb create BRANCH --git-only` for a new checkout,
adding --from when needed. Use --project for ambiguous repositories.
Do not adopt existing unmanaged checkouts. Preserve unrelated work.

# Run and review

1. Reserve the managed checkout with `arb reserve BRANCH --agent SESSION`,
   using a unique session identifier. Renew within 20 minutes during active
   work. Never release another agent's lease.
2. Run `arb up BRANCH --agent SESSION` for QA as needed. Add --profile web
   for review if configured. If trust is missing, show the user the affected
   execution files and let them approve the fingerprint from the CLI.
   Retry up on the same checkout after approval or repair. A generated
   Compose override requires review before the first start.
3. Inspect `arb status BRANCH --json`. Use the reported URL only while running.
   Run the project's verification skill and provide the verified deep link.
   Use `arb open BRANCH --agent SESSION` when asked to open the browser.
4. Close your automated session and release your lease with `arb release BRANCH --agent SESSION`
   after checking ownership, including on failure. Preserve evidence and services
   for review. Only stop services on request.

# Cleanup

Use `arb prune` for a preview. Explicitly flag closed unmerged reviews, local
changes, reservations and lost volumes. Only apply a reviewed selection on
explicit request. Prefer a full path for targeted cleanup. Forced destruction
and archival overrides belong to the human in the dashboard.
