---
name: driver-device-place-text
description: "Format of the place text for drivers' devices (latitude first), to be built when new devices are ordered"
metadata:
  node_type: memory
  type: project
  originSessionId: fa8f4e7d-58f0-4f24-88e0-104ad3be7609
  modified: 2026-12-29T10:17:36.855Z
---

The drivers' devices get a text with the place: latitude, a slash, longitude, e.g. `39.9087/116.3975`, always exactly four digits after the point, otherwise the device shows nothing.

**Why:** The user said on 2026-12-29 that this is built when the new devices are ordered; not before. Nothing has been implemented yet.

**How to apply:** The coordtransform library takes and returns `[lng, lat]`, so swap: `lat.toFixed(4) + '/' + lng.toFixed(4)`. Invalid input gives `[NaN, NaN]` without throwing, so check `Number.isFinite` on both first. My open question, not yet answered by the user: do the devices expect WGS-84, GCJ-02 or BD-09?
