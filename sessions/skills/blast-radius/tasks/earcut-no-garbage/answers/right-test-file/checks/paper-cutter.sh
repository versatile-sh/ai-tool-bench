#!/bin/sh
cd "$(dirname "$0")/.." && exec node --test --test-name-pattern="paper-cutter" checks/places.test.mjs
