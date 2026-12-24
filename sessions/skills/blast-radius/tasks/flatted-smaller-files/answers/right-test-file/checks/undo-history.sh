#!/bin/sh
exec node --test --test-name-pattern="^undo-history$" checks/places.test.cjs
