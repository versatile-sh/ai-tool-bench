import { describe, expect, test } from 'bun:test'
import {
  firstSort,
  jobName,
  labelled,
  lostIn,
  rises,
  sorted,
  sortOf,
  sortWord,
  spreadOf,
  typed,
  unchanged,
  type Column,
  type Proof,
  sharedPrefix,
} from './proofs.ts'

const proof = (id: string, change: number, kept: [number, number] = [10, 10]): Proof => ({
  id,
  job: id,
  value: [100, 100 + change],
  change,
  kept,
  wanted: 10,
})

const list = [proof('same', 0.4), proof('small', -20, [10, 7]), proof('big', -60), proof('grew', 30)]

const ids = (proofs: Proof[]): string[] => proofs.map(({ id }) => id)

const under = (column: Column, back = false) => ids(sorted(list, { by: column, back }, ({ id }) => id))

const moved = (...changes: number[]) => spreadOf(changes.map((change) => proof(String(change), change)))

const job = (without: number, own: number): Proof => ({
  id: 'job',
  job: 'job',
  value: [1, 1],
  change: 0,
  right: [
    { passed: without, total: 5 },
    { passed: own, total: 5 },
  ],
})

describe('the examples of a test', () => {
  test('open with the biggest saving in price, and in a list of texts with what is lost first', () => {
    const texts: Column[] = ['name', 'without', 'with', 'change', 'lost']
    expect(firstSort(list, ['name', 'price', 'right'])).toEqual({ by: 'price', back: false })
    expect(firstSort(list, texts)).toEqual({ by: 'lost', back: true })
    expect(firstSort([proof('saves', -40), proof('grows', 5)], texts)).toEqual({ by: 'change', back: false })
  })

  test('take the head that the address names, and no head that the table does not have', () => {
    const first = { by: 'price', back: false } as const
    const heads: Column[] = ['name', 'price', 'right']
    const asked = [null, 'nonsense', 'gain', 'lost', 'right', 'right-back'].map((word) =>
      sortWord(sortOf(word, heads, first)),
    )
    expect(asked).toEqual(['price', 'price', 'price', 'price', 'right', 'right-back'])
  })

  test('put the best of a head on top, and turn round on the second click', () => {
    expect(under('price')).toEqual(['big', 'small', 'same', 'grew'])
    expect(under('price', true)).toEqual(['grew', 'same', 'small', 'big'])
    expect(under('name')).toEqual(['big', 'grew', 'same', 'small'])
    expect(under('lost')).toEqual(['big', 'same', 'grew', 'small'])
    expect(under('lost', true)).toEqual(['small', 'grew', 'same', 'big'])
  })

  test('keep a job that was not measured under a head below the others, either way', () => {
    const timed = (id: string, without: number, own: number): Proof => ({
      ...proof(id, 0),
      measures: [{ id: 'wait', value: [without, own] }],
    })
    const rows = [proof('none', 0), timed('slower', 4, 6), timed('faster', 4, 2)]
    const timely = (back: boolean) => ids(sorted(rows, { by: 'wait', back }, ({ id }) => id))
    expect(timely(false)).toEqual(['faster', 'slower', 'none'])
    expect(timely(true)).toEqual(['slower', 'faster', 'none'])
  })

  test('count the most right answers as the best, and say which way the values run', () => {
    const rows = [Object.assign(job(5, 4), { id: 'worse' }), Object.assign(job(3, 5), { id: 'better' })]
    expect(ids(sorted(rows, { by: 'right', back: false }, ({ id }) => id))).toEqual(['better', 'worse'])
    const run = (['price', 'right'] as const).flatMap((column) => [
      rises({ by: column, back: false }),
      rises({ by: column, back: true }),
    ])
    expect(run).toEqual([true, false, false, true])
  })

  test('give the spread only of examples that went both up and down', () => {
    expect(moved(0.3, -1.2, 4.8, 2.4)).toEqual([1, 5])
    expect(moved(12, 3)).toBeUndefined()
    expect(moved(-12, 0.4)).toBeUndefined()
  })

  test('call an example unchanged only when its size barely moved and nothing was lost', () => {
    expect(list.filter(unchanged).map(({ id }) => id)).toEqual(['same'])
    expect(unchanged(proof('kept less', 0.2, [10, 9]))).toBe(false)
    expect(lostIn(proof('some', -5, [10, 7]))).toBeCloseTo(0.3)
  })

  test('count a job that passes less often as lost, and one that passes more as changed', () => {
    expect(lostIn(job(5, 4))).toBeCloseTo(0.2)
    expect([unchanged(job(5, 5)), unchanged(job(4, 5)), unchanged(job(5, 4))]).toEqual([true, false, false])
  })

  test('say what a command ran on only where the command alone does not tell rows apart', () => {
    expect(labelled(['cd a && ls', 'cd b && ls -l', 'cd c && ls -l', undefined]).rows).toEqual([
      { job: 'ls', command: true },
      { job: 'ls -l  # b', command: true },
      { job: 'ls -l  # c', command: true },
      undefined,
    ])
  })

  test('tell a job by what it asks and its library', () => {
    expect(jobName('fix-toml', 'fix')).toEqual({ job: 'toml', asks: 'fix' })
    expect([jobName('greet', 'fix'), jobName('greet', undefined)]).toEqual([
      { job: 'greet' },
      { job: 'greet' },
    ])
  })

  test('say one command once when every row ran it', () => {
    expect(labelled(['cd a && ls', 'cd b && ls'])).toEqual({
      rows: [
        { job: 'a', command: false },
        { job: 'b', command: false },
      ],
      each: 'ls',
    })
  })

  test('write a command as a person knows it, without its preparation', () => {
    expect(
      typed('cd /inputs/flask && git diff -U0 bc098406af9537aacc436cb2ea777fbc9ff4c5aa HEAD -- setup.py'),
    ).toEqual({ command: 'git diff -U0 bc09840 HEAD -- setup.py', context: 'flask' })
    expect(typed('mkdir /tmp/g && cp .git/HEAD /tmp/g && git reset -q HEAD~5 && git status')).toEqual({
      command: 'git status',
    })
    expect(
      typed(
        'export PATH=/case/bin:$PATH REPORT=$INPUT_FIXTURES/tests/fixtures/pytest_captured_dict_diff_raw.txt && pytest -q --tb=short',
      ),
    ).toEqual({ command: 'pytest -q --tb=short', context: 'captured dict diff' })
    expect(typed('cd django/conf && tail -n +1 $(git ls-files)')).toEqual({
      command: 'tail -n +1 $(git ls-files)',
      context: 'django/conf',
    })
    expect(typed('$INPUT_ESBUILD/package/bin/esbuild --minify < index.js')).toEqual({
      command: 'esbuild --minify < index.js',
    })
  })
})

describe('what every id of a test starts with', () => {
  test('is what the ids share, up to a dash', () => {
    expect(sharedPrefix(['minify-repo-multer', 'minify-repo-qs'])).toBe('minify-repo-')
    expect(sharedPrefix(['minify-repo-multer', 'minify-paste-qs'])).toBe('minify-')
  })

  test('is nothing when a test has one item or the ids share nothing', () => {
    expect(sharedPrefix(['minify-repo-multer'])).toBe('')
    expect(sharedPrefix(['lib-express-js', 'test-app-js'])).toBe('')
  })
})
