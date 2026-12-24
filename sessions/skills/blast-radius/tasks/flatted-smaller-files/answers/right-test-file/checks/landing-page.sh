#!/bin/sh
exec node --test --test-name-pattern="^landing-page$" checks/places.test.cjs
