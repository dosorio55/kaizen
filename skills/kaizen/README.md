# Kaizen skill

This is a portable Agent Skills wrapper around the `kaizen` executable. The application remains installed separately on `PATH`; the skill contains instructions rather than duplicated Go source or binaries.

Install the executable from the repository first:

```bash
go install ./cmd/kaizen
```

Then copy or link this directory into the skill location used by the target harness. See the integration documentation under `docs/integrations/` for concrete layouts.
