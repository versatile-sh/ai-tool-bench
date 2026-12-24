import { afterAll, beforeAll, describe, expect, setDefaultTimeout, test } from 'bun:test'
import { fileAt } from './files.server.ts'
import { invented, type Invented } from './invented.ts'
import { trial } from './trial.ts'
import { faults } from './validate.ts'

/** Every file is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const promise = (name: string, check: string, broken: string[]) => ({
  name,
  check,
  broken,
  arm: 'rtk',
  words: `The words about ${check}.`,
  where: `https://example.org/${check}`,
  total: 5,
  passed: 5 - broken.length,
})

const COMMANDS = {
  'git-log-20': 'git log -n 20',
  'git-diff-stat': 'git diff --stat',
  list: 'ls -la',
  read: 'cat setup.py',
  search: 'grep -rn session src',
}

const ofCommands = (id: string, more?: object): Invented => ({
  id,
  more,
  names: Object.keys(COMMANDS),
  commands: Object.values(COMMANDS).map((command) => `cd /inputs/flask && ${command}`),
  wanted: [9, 9, 9, 9, 9],
  sides: [
    { name: 'raw', role: 'baseline', values: [100, 100, 100, 100, 100] },
    { name: 'rtk', role: 'candidate', values: [80, 120, 80, 80, 80] },
  ],
})

/** A test with three promises, two of them broken, and one without any. */
const TESTS = {
  ...invented(
    ofCommands('rtk-commands', {
      promises: [
        promise('the exit code stays', 'exit-code', []),
        promise('never longer', 'not-longer', ['git-log-20', 'git-diff-stat']),
        promise('every cut is announced', 'announced', ['git-log-20']),
      ],
    }),
  ),
  ...invented(ofCommands('rtk-scale')),
}

const text = (path: string): string => fileAt(path)?.body ?? ''
const isFound = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null
const read = (path: string): Record<string, unknown> => {
  const parsed: unknown = JSON.parse(text(path) || 'null')
  if (!isFound(parsed)) throw new Error(`${path} holds nothing`)
  return parsed
}

describe('a test that checks what the project of a tool promises', () => {
  const { begin, end } = trial(TESTS)
  beforeAll(begin)
  afterAll(end)

  test('holds each promise with the words of the project and what broke it', () => {
    const file = read('/data/v1/tests/rtk/rtk-commands.json')
    expect(faults(file, read('/data/v1/schema.json'))).toEqual([])
    expect(file).toMatchObject({
      promises: {
        broken: 2,
        of: 3,
        sentence: {
          en: '2 of 3 promises were broken at least once.',
          'pt-br': '2 de 3 promessas foram quebradas pelo menos uma vez.',
        },
        each: [
          {
            id: 'every cut is announced',
            name: { en: 'Cuts announced', 'pt-br': 'Cortes avisados' },
            says: 'The words about announced.',
            source: 'https://example.org/announced',
            held: 4,
            of: 5,
            broken_in: ['git-log-20'],
          },
          { id: 'never longer', held: 3, broken_in: ['git-log-20', 'git-diff-stat'] },
          { id: 'the exit code stays', held: 5, broken_in: [] },
        ],
      },
    })
  })

  test('says them in the map, in both languages', () => {
    expect(text('/llms.txt')).toContain(
      '- Promises of the project: 2 of 3 promises were broken at least once. Cuts announced: broken in 1 of 5. Outputs never longer: broken in 2 of 5. Exit codes passed through: held in all 5.',
    )
    expect(text('/pt-br/llms.txt')).toContain(
      '- Promessas do projeto: 2 de 3 promessas foram quebradas pelo menos uma vez. Cortes avisados: quebrada em 1 de 5.',
    )
  })

  test('quotes the project in the long text and names what broke the promise', () => {
    expect(text('/llms-full.txt')).toContain(
      '  - Cuts announced: broken in 1 of 5. The project says: “The words about announced.” (https://example.org/announced). Broken by: `git log -n 20`.',
    )
  })

  test('is the only one with promises', () => {
    expect(read('/data/v1/tests/rtk/rtk-scale.json')).not.toHaveProperty('promises')
  })
})
