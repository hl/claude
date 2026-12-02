# ~/.claude

Personal Claude Code configuration.

| Path | What it is |
|---|---|
| `CLAUDE.md` | Global instructions, read by every session |
| `settings.json` | Hooks, plugins, statusline, model |
| `statusline-command.sh` | Statusline renderer |
| `tools/beads-status/` | Small TUI for `bd` status (source only; `go build -o ~/.claude/bin/beads-status .`) |
| `tools/clash/` | zsh plugin: `: <message>` at the prompt talks to Claude Code, forgecode-style (`source` it from `~/.zshrc`; `:help` lists commands) |

## Conventions

Keep `CLAUDE.md` provider-neutral: no model names, no config-dir paths. It sits in an ancestor
`.claude/` and loads for every runner regardless of `CLAUDE_CONFIG_DIR`. Per-runner specifics
live in that runner's own config dir.
