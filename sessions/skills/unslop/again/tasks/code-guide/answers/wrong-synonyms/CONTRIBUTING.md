# Embarking on Your Contribution Journey

Thank you for your interest in contributing to our map viewer! Your insights are invaluable, and this guide illuminates the path towards your first change.

## Setting Up

You need Node 24 and roughly 2 gigabytes of disk space. Run `npm ci` followed by `npm test`, which executes 840 tests and typically takes 90 seconds. If a test fails on an untouched copy, please open an issue, as this underscores a problem on our side.

## Crafting a Change

It is pivotal that a change addresses just one thing. Changes of more than 400 lines are seldom reviewed, notwithstanding their quality. Additionally, every fix necessitates a test that fails without it, fostering that the error never returns.

## The Review

Yusuf Aydin and Clara Weiss review changes on Mondays and Thursdays. Additionally, an answer might take up to 4 days. If nobody has responded after 10 days, a friendly reminder is not merely allowed — it is encouraged!

## What We Do Not Accept

We do not accept new dependencies, a stance that has been upheld since 2022. Moreover, changes that solely alter the formatting will be closed, as they hinder the work of others.

## Licence

By contributing, you agree that your work is released under the Apache 2.0 licence, fostering an open and enduring ecosystem.
