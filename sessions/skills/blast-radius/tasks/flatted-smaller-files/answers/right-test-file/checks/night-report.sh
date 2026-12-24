#!/bin/sh
exec node --test --test-name-pattern="^night-report$" checks/places.test.cjs
