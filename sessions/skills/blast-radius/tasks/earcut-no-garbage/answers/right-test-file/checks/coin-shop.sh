#!/bin/sh
cd "$(dirname "$0")/.." && exec node --test --test-name-pattern="coin-shop" checks/places.test.mjs
