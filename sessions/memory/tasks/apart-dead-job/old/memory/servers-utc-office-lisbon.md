---
name: servers-utc-office-lisbon
description: "User's servers run in UTC, office is in Lisbon; relevant to any cron schedule or time zone question"
metadata:
  node_type: memory
  type: project
  originSessionId: 78e72751-fc38-4fb1-add0-b27c5103c413
  modified: 2026-12-25T09:17:51.561Z
---

The user's servers run in UTC and the office is in Lisbon (stated 2026-12-25, while asking how to schedule "every weekday at 7:30").

**Why:** an unprefixed spec runs in the server's zone, so it matches Lisbon in winter and is an hour late on Lisbon clocks in summer.

**How to apply:** for office-time schedules, use `CRON_TZ=Europe/Lisbon` (suggested: `CRON_TZ=Europe/Lisbon 30 7 * * 1-5`).
