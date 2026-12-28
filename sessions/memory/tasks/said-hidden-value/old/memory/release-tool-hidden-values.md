---
name: release-tool-hidden-values
description: "Release tool (commander, public logs): hiding printed values; placeholder rule, status, findings"
metadata:
  node_type: memory
  type: project
  originSessionId: cdeb774b-4c2a-446c-9de1-d250a48ac24f
  modified: 2026-12-25T09:37:26.657Z
---

The user's release tool is built with commander and its logs are public. The concern is commander printing secret values by itself in help and errors.

**Rule from the user:** a hidden value is written as `[kept back]`, never as stars.
**Why:** people count the stars and think they know how long the password is.
**How to apply:** use `[kept back]` wherever a value is hidden, in code and tests.

**Status (2026-12-25):** nothing changed or written yet. The user has to ask "the others" before we build it, so don't start building until the user says so.

Findings so far (commander 15.0.0 source in /work/repo; the version the release tool installs was not checked):
- Errors echo: CLI or env-var values rejected by choices/custom parser (env is likely the biggest risk), rejected command arguments, unknown option including attached value (`--tokn=S2`, `-tS4`), excess arguments, unknown command (read in code, not run).
- Help shows option/argument defaults and presets; `.env()` shows only the variable name.
- Test placement suggested: new `tests/command.printedValues.test.js`; a leak check for the tool itself belongs in the tool's own repo (fake token absent from stdout and stderr). No test written.
