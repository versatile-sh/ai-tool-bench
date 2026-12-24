#!/bin/sh
cd "$(dirname "$0")/.." && exec node --test --test-name-pattern="land-office" checks/places.test.mjs
