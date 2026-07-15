# Agent Skills integration

Kaizen's `skills/kaizen/` directory follows the Agent Skills layout and can be installed in a compatible harness without changing the Go application.

A common user-global layout is:

```text
~/.agents/skills/kaizen/
├── SKILL.md
└── README.md
```

Harness-specific discovery locations may differ. In every case:

1. Install the `kaizen` executable on `PATH`.
2. Install the `skills/kaizen/` directory in the harness's skills location.
3. Allow the agent to execute the exact `kaizen` commands described by the skill.

The skill is only an adapter. All persistence and query behavior belongs to the same user-global executable and SQLite database, so multiple compatible harnesses share one improvement history.
