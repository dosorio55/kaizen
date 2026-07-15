# Kaizen

Kaizen captures explicit improvements for agentic harnesses so they can be reviewed and applied deliberately later. Stage 1 provides a user-global Go command backed by a local SQLite database; it does not triage or apply changes.

## Install

```bash
go install ./cmd/kaizen
```

With the default Go configuration, the executable is installed at `~/go/bin/kaizen`. Ensure `$(go env GOPATH)/bin` is on the `PATH` inherited by your terminal and agent harness.

If `kaizen` is not found after installation, add the Go binary directory to your shell configuration and open a new terminal:

```bash
export PATH="$HOME/go/bin:$PATH"
```

## Use

Capture only after explicit user intent:

```bash
kaizen capture \
  --observation "The builder started Docker without asking" \
  --desired "Ask before starting heavy local services" \
  --agent builder \
  --tags docker,permissions
```

Read pending entries or search the full history:

```bash
kaizen list
kaizen list --status all --json
kaizen search "docker permissions"
```

Use `--json` when another program or agent consumes the result.

## Data

The database path is resolved in this order:

1. `KAIZEN_DB`, when set.
2. `$XDG_DATA_HOME/kaizen/kaizen.db`, when `XDG_DATA_HOME` is set.
3. `~/.local/share/kaizen/kaizen.db`.

The executable, database, and agent skill are independent:

```text
~/go/bin/kaizen
~/.local/share/kaizen/kaizen.db
~/.config/opencode/skills/kaizen/SKILL.md
```

See [`kaizen-spec.md`](kaizen-spec.md) for the long-term design and [`docs/integrations`](docs/integrations) for skill installation.

## Uninstall

Remove the installed command:

```bash
rm ~/go/bin/kaizen
```

The database is kept separately, so uninstalling the command does not delete captured improvements. To permanently delete all Kaizen data as well:

```bash
rm -rf ~/.local/share/kaizen
```

The second command is irreversible and removes the complete global improvement history.
