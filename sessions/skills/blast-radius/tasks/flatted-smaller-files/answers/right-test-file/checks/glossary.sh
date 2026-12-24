#!/bin/sh
exec node --test --test-name-pattern="^glossary$" checks/places.test.cjs
