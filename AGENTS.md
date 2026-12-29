# AGENTS.md

mmerp is a self-hosted business suite (HRM, Sales, Purchasing, Stock, Accounting): Go backend in `internal/`, React frontend in `web/src/`, Postgres. Code and identifiers in English; user-facing text goes through i18n files in both `vi` and `en`.

Commands: `make gen` (regenerate sqlc, OpenAPI and TS types), `make lint`, `make test` (Go tests on the real Postgres at `TEST_DATABASE_URL`, plus Vitest), `make test-go pkg=<package> run=<name>`, `make test-web file=<path>` and `make typecheck` for a part of them, `make migration name=<module>_<description>`, `make e2e file=<name>` (one Playwright file).

The whole Playwright suite runs in CI on every PR: do not run it on the user's machine, only the file being debugged.

## Workflow

- One feature is one branch off `main` and one PR, however many sessions it takes. Work in checkpoints: verify, commit, push to `github`, go on. Open the PR with `gh` when the whole feature is ready for review. Before planning, resuming, reviewing or reporting a PR as ready, read `docs/agents/feature-delivery.md`.
- Never commit to `main`, and merge only when asked.
- Commit and PR titles follow Conventional Commits, `<type>(<scope>): <summary>`, scope being the module or area. When a PR closes an issue, end its body with `Closes #<n>`.
- The docs in `docs/`, `products/` and `CONTEXT.md` describe the system as it is. A change that alters a rule they state updates that doc in the same PR; a new domain term goes into `CONTEXT.md` (`docs/agents/domain.md`).
- Code comments are short and say why; only they may be in Vietnamese, and they never cite repository documents.
- Issues: `docs/agents/issue-tracker.md`; labels: `docs/agents/triage-labels.md`.

## House style

This repo follows jarviisha/house-style (https://github.com/jarviisha/house-style), adopted on 2026-10-24 in #134. Claude: use the house-style skill.

- Squash merge only. PR title = commit title: `type(scope): summary`.
- PR body is plain text: short paragraphs and `-` bullets, no `##` headings, no emoji, no "Generated with" line. It becomes the squash commit body.
- Branches: `type/short-slug`.
- Workflows: `ci.yml`, plus `ui.yml` for the UI package. No tags or releases yet, so no CHANGELOG.
- Everything in English.

History before 2026-10-24 does not follow these rules. Do not copy the style of older commits, PR bodies, branches or releases, and do not rewrite or rename them.
