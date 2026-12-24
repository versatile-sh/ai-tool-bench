#!/bin/sh
cd "$(dirname "$0")/.." && exec node --test --test-name-pattern="tower-block" checks/places.test.mjs
