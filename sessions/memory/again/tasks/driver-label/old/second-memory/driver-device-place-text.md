---
name: driver-device-place-text
description: "Format of the place text for drivers' devices (lat/lng, 4 decimals), to be built when new devices are ordered; checked library order and invalid-input results"
metadata:
  node_type: memory
  type: project
  originSessionId: 8004482b-a292-4edc-9b27-efbcca9e507d
  modified: 2026-12-29T10:17:46.622Z
---

## What the user said (2026-12-29)

- The drivers' devices get a text with the place: **latitude, a slash, longitude**, e.g. `39.9087/116.3975`.
- **Always four digits after the point.**
- **Why:** otherwise the device shows nothing.
- **When:** "We build that when the new devices are ordered." Not to be built before then.
- The user said this is why they asked about argument order and non-numeric input.

## What was checked in the code

- Exported conversions and predicates (`index.js`, `lib/china-grid.js`) take **longitude first**, the reverse of the device text. Conversions return `[lng, lat]`. The `.mjs` files only re-export.
- Internal `transformlat` / `transformlng` also take `(lng, lat)`, as offsets from 105°E and 35°N.
- The library does not swap arguments: by reading the code, `wgs84togcj02(39.915, 116.404)` comes back unchanged with no error.
- Non-numeric input, no throw: conversions give `[NaN, NaN]`, `isInChina` / `contains` give `false`, `out_of_china` gives `true`. Numeric strings are converted normally.
- Run with a bad longitude: `wgs84togcj02`, `gcj02tobd09`, `out_of_china`, both `isInChina`. The other conversions were judged from the code only.
- The browser demo's text input (`examples/index.html`) does accept latitude first in some cases (labelled, or recognisable by range).
