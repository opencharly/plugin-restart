# AGENTS.md — plugin-restart

Standalone plugin repo owning the `charly restart` command (`subcommand:restart`). The plugin is the
Go module `github.com/opencharly/plugin-restart` at the repository root, and the root `charly.yml` is
its plugin candy (DESIGN §4.1).

Canonical files:

- `charly.yml` — the `plugin-restart:` plugin candy (`module:`, `provide:`, `need:`) and the
  `restart` skill node.
- `plugin.go` — `NewMeta()` / `NewServer()` and the `run` row.
- `command.go` — the two transitions.
- `schema/restart.cue` — `#RestartSubcommand` (D-CLI-8).
- `params/cue_types_gen.go` — generated from the schema; never edited by hand.
- `.agents/skills/restart/SKILL.md` — the `charly restart` reference.
- `README.md` — user overview only.

## Load these skills first (R0)

- `/charly-automation:restart` — the command.
- `/charly-internals:plugin` — the plugin authoring reference. Load before touching the server or the
  manifest.
- `/charly-internals:git-workflow` — before any git or PR action.

## Build / validate / test

- `charly candy params plugin-restart` regenerates `params/` from `schema/restart.cue`; run it after
  any change of the schema, and commit the result.
- `go build ./...` and `go test ./...` at the repo root.
- `charly box validate` at the repo root.
- The merge gate is the org-wide `charly/pr-validator` (`validate / validate`); this repo has no
  per-repo gate.

## Landing

PR-only. The rulebook is `AGENTS.md` in `opencharly/opencharly`; this file only adds what is this
repo's.
