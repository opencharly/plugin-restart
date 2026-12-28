# AGENTS.md — plugin-restart

Standalone plugin repo owning the `charly restart` command (`subcommand:restart`). The plugin is the
Go module `github.com/opencharly/plugin-restart` at the repository root, and the root `charly.yml` is
its plugin candy (DESIGN §4.1).

Canonical files:

- `charly.yml` — the `plugin-restart:` plugin candy (`module:`, `provide:`, `need:`, `step:`) and the
  `restart` skill node.
- `plugin.go` — `NewMeta()` / `NewServer()` and the `run` row.
- `command.go` — the two transitions.
- `schema/restart.cue` — `#RestartSubcommand` (D-CLI-8).
- `.agents/skills/restart/SKILL.md` — the `charly restart` reference.
- `README.md` — user overview only.

## Load these skills first (R0)

- `/charly-automation:restart` — the command.
- `/charly-internals:plugin` — the plugin authoring reference. Load before touching the server or the
  manifest.
- `/charly-internals:git-workflow` — before any git or PR action.

## Build / validate / test

- `go build ./...` and `go test ./...` at the repo root. No code is generated from the schema: core
  reads `schema/restart.cue` itself, and `command.go` holds the matching Go type by hand.
- `charly box validate` at the repo root.
- The merge gate is the org-wide `charly/pr-validator` (`validate / validate`); this repo has no
  per-repo gate.

## Landing

PR-only. The rulebook is `AGENTS.md` in `opencharly/opencharly`; this file only adds what is this
repo's.
