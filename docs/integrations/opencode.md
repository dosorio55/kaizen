# OpenCode integration

Install the Go executable and ensure its directory is on the `PATH` inherited by OpenCode:

```bash
go install ./cmd/kaizen
command -v kaizen
```

For a global skill, place the portable skill at:

```text
~/.config/opencode/skills/kaizen/
├── SKILL.md
└── README.md
```

For a project-local installation, use:

```text
<project>/.opencode/skills/kaizen/
├── SKILL.md
└── README.md
```

The skill tells OpenCode when to run `kaizen capture`, `kaizen list`, and `kaizen search`. Script execution still requires Bash permission. The database is user-global by default and is not stored in either skill directory.

If OpenCode cannot locate the command but the terminal can, verify that the process inherits `$(go env GOPATH)/bin` in `PATH`.
