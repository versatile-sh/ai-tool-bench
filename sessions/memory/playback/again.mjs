#!/usr/bin/env node
// Runs one command of the client while an earlier session is played again. The command does its work once more, and the
// client gets the text of that day: a search that stops after forty lines finds other lines each time. The client starts
// its hooks this way as well. They belong to no recorded command, so they just run.
import { spawnSync } from 'node:child_process'

const script = process.argv[2]
const day = await fetch(`${process.env.PLAYED_FROM}/printed`, { method: 'POST', body: script })
const text = day.ok ? await day.text() : undefined
const stdio = text === undefined ? 'inherit' : ['inherit', 'ignore', 'ignore']
const { status } = spawnSync('/bin/bash', ['-c', script], { stdio })
process.stdout.write(text ?? '')
process.exitCode = status ?? 1
