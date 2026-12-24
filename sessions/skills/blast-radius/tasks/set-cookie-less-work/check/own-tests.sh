#!/bin/sh
cat >/tmp/names.mjs <<'END'
import { after, afterEach, before, beforeEach, describe, it } from 'node:test'
Object.assign(globalThis, { after, afterEach, before, beforeEach, describe, it })
END
for file in set-cookie-parser split-cookies-string fetch; do
  node --import /tmp/names.mjs "test/$file.js" >/tmp/said 2>&1 || { cat /tmp/said; exit 1; }
done
