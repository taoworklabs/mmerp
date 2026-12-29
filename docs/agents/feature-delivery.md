# Feature delivery

Small tasks, small commits, feature-sized PRs. One feature is one branch and one PR, however large it is and however many sessions it takes.

## From design to merge

1. The user approves the design. Its scope is the scope of the PR; other work that turns up becomes a feature of its own.
2. Split the work into checkpoints in a [plan](#plan). A small change, such as one bug fix, needs no plan.
3. For each checkpoint: code, run its targeted verification, commit, push, record the evidence, report briefly, go on to the next. A push without a PR runs no CI.
4. Merge `main` into the branch at checkpoint boundaries when it has moved. Never rebase a pushed branch; the squash merge cleans the history.
5. Do the [feature review](#review), then open the PR. Full CI runs on it.
6. Report [ready to merge](#ready-to-merge). Merge only when the user asks.

Do not wait for approval between checkpoints. Stop for a business decision the design leaves open, a change of scope, or an action that needs a permission you were not given.

**Splitting a feature into several PRs** needs a named reason: a part must ship on its own, migrations must stay compatible between releases, a part must be revertible on its own, or a dependency or integration risk calls for it. Lines changed, number of tasks and context size are not reasons.

## Plan

One local markdown file that is not committed. A session in another worktree reads it by its absolute path. Every checkpoint is small enough to verify and commit by itself:

```markdown
- [ ] C1. <name>
  - Scope:
  - Depends on:
  - Acceptance:
  - Verify: make test-go pkg=./internal/modules/hrm run=TestX
  - Commit: feat(hrm): <summary>
  - Evidence: <SHA, command, result, CI run URL if any>

## Before the PR
- [ ] Integration verification
- [ ] Cumulative diff review
- [ ] Docs match the behaviour
- [ ] Delivery: main merged in, migrations in order, make gen leaves no diff, PR title and body

## Handoff
- Branch, approved design, limits of the scope
- Next step, open questions, decisions waiting on the user
- Last main SHA merged in, uncommitted work
- Databases that already ran this branch's migrations
```

## Verification

| To check | Run |
| --- | --- |
| A Go package | `make test-go pkg=./internal/modules/hrm` |
| Go tests by name | `make test-go pkg=./internal/modules/hrm run=TestX` |
| A Vitest file | `make test-web file=src/accounting/balance.test.ts` |
| TypeScript | `make typecheck` |
| A Playwright file | `make e2e file=payroll` |

- The exit code decides, not a reading of the log. With `pkg` or `run`, `make test-go` fails when no test passed: nothing matched, or every match was skipped. A subtest is `run='TestX/case'` or `run='TestX/(a|b)'`; patterns it cannot count for certain are refused. Vitest and Playwright fail when no file matches. The exit code misses two cases, so check the counts there: one wrong name among several in `run`, and a Vitest or Playwright file whose tests are all skipped.
- The full suites are CI's work. To run them before there is a PR, for a checkpoint whose risk targeted tests do not cover: `gh workflow run ci.yml --ref <branch>`. That run never satisfies the PR's required checks.
- Evidence belongs to the revision it was taken on. After a later change, redo what the change affects, not everything:

| Change since the evidence | Redo |
| --- | --- |
| Code, including fixes from a review | The verification of the affected part |
| Logic, after a review | Also the review of the affected part |
| `main` merged in | The verification of what both sides touched, and the migration order |
| Only wording, comments or docs | Reread the changed text |

## Review

- **Checkpoint review**, right after a checkpoint that touches money, payroll, tax, permissions, a migration that converts data, or a contract between modules. It covers that checkpoint's diff.
- **Feature review**, before every PR. It covers `git diff github/main...HEAD` against the design and the acceptance criteria: consistency across checkpoints, business correctness, regressions, migrations, generated code, docs, needless abstractions, missing tests.

Use a fresh context for every checkpoint review, and for the feature review when the feature had one or took more than one session. The reviewer only reads, and gets the design, the criteria and the diff, not the author's conclusions. When the diff is too large for one context, split the review by domain or dependency, then review how the parts fit together. A review adds no PR and no approval step.

## Migrations on a long branch

A fresh database runs migrations in file name order; an existing one runs only those it lacks, so the order can differ, and CI tries only the first case.

- Before the PR, and after every merge of `main`, this branch's migrations sort after all of `main`'s. `make lint` checks it against the `main` you last fetched, and `make migration` names a file after the newest one in the branch.
- Rename or edit a migration only while it is not on `main` and has run on no database that must be kept: a database that ran the old name refuses to start (`schema_newer_than_binary`). Recreating a dev database deletes its data, so ask first. For a database that must be kept, stop and ask; never edit `schema_migrations`.
- A migration that converts existing data has an upgrade test: `main`'s schema with old rows, then the migration, then a check of the result.

## Resuming in another session

1. Read the plan, its evidence and the handoff.
2. Compare them with `git status`, the current branch, `git log github/main..HEAD` and the branch on GitHub.
3. Where they differ, trust Git. A ticked checkpoint without its commit is not done; a commit without a tick is verified again before it is ticked.
4. Keep uncommitted changes as they are and find out which checkpoint they belong to. Never reset, overwrite or drop them; ask when their owner is unclear.
5. Correct the plan, then continue.

## Ready to merge

Report it only when all of this holds for the latest commit of the PR:

- `check` and `image` pass on a `pull_request` run, and the branch contains the latest `main`.
- Every workflow the diff should trigger is there and passed. `UI kit` runs when `packages/ui/**` or its workflow changes. It is not a required check, so GitHub does not stop a merge without it, and `CI` does not run its tests.
- Review findings are resolved, and the evidence is still valid.

When a required check stays pending: resolve a merge conflict and push; after the base branch changed to `main`, close and reopen the PR; after a commit with a skip directive such as `[skip ci]`, push one without it. Never bypass the ruleset.

## When CI on main fails

Report it to the user at once: the run, the job and test, the commit, the class below and what you propose. Compare with the PR's green run, and rerun the failed job once.

| Class | Sign | Do |
| --- | --- | --- |
| Regression | Fails again, or reproduces on that commit | Fix it or propose a revert, by PR, before other work. Report no other PR as ready until `main` is green |
| Flaky test | Passes on the rerun of the same code | Name the test; open an issue when it happens again |
| Infrastructure | Fails outside the tests: downloads, runner, services | Rerun later; report it when it persists |
| Unknown | Not enough evidence | Treat it as a regression |
