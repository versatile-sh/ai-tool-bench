import { describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { CEILINGS } from '../data/ceilings.ts'
import { START_PRICES } from '../data/start-prices.ts'
import { repository } from './trial.ts'

const linesOf = (name: string): string[] =>
  readFileSync(join(repository, 'docs/site', name), 'utf8').split('\n')

/** What the image takes from the repository; a stage of its own build is no part of it. */
const copied = linesOf('Dockerfile')
  .filter((line) => line.startsWith('COPY ') && !line.includes('--from='))
  .flatMap((line) => line.split(' ').slice(1, -1))

/** The parts of the repository that the build may see at all. */
const seen = linesOf('Dockerfile.dockerignore').flatMap((line) =>
  line.startsWith('!') ? [line.slice(1)] : [],
)

describe('the image of the site', () => {
  test('may see everything that it copies', () => {
    expect(linesOf('Dockerfile.dockerignore')[0]).toBe('*')
    expect(copied).toContain('results')
    for (const source of copied)
      expect(seen.some((rule) => source === rule || source.startsWith(`${rule}/`)) && source).toBe(source)
  })

  test.each([
    'results/a.json',
    'cases/a/case.toml',
    'skills/a.toml',
    'sessions/skills/a/plan.toml',
    'docs/METHOD.md',
    CEILINGS,
    START_PRICES,
  ])('holds the data that pages are made from: %s', (path) => {
    expect(copied.some((source) => new Bun.Glob(`${source}{,/**}`).match(path))).toBe(true)
  })
})
