import { describe, expect, test } from 'bun:test'
import { Glob } from 'bun'
import { join } from 'node:path'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { Code } from './code.tsx'
import { COLOUR_LIMIT, languageFor, paint, type Language } from './paint.server.ts'
import { piecesOf, type Painted } from './painted.ts'

const languages: Language[] = [
  'shell',
  'git',
  'grep',
  'tests',
  'python',
  'javascript',
  'json',
  'data',
  'html',
  'markdown',
  'text',
]

const plain = (painted: Painted) =>
  piecesOf(painted)
    .map((piece) => piece.text)
    .join('')

const coloured = (painted: Painted): [string, string][] =>
  piecesOf(painted).flatMap((piece) => (piece.kind ? [[piece.kind, piece.text]] : []))

const evidence = join(import.meta.dir, '../../../../results/evidence')
const published = [...new Glob('*/*.txt').scanSync(evidence)]

const hostile = [
  '',
  '\n\n',
  '<script>alert("x")</script> & \'quotes\'',
  'unterminated "string\n\'and another\n/* and a comment',
  'emoji \u{1F9AB} inside "a \u{1F9AB} string" # and \u{1F9AB} comment',
  `${'a/'.repeat(4000)} ${'"\\'.repeat(2000)}`,
  '\t\u0007 control \u001B[31mcolour\u001B[0m',
]

describe('a coloured text', () => {
  test('keeps every character in every language', () => {
    for (const text of hostile)
      for (const language of languages) expect(plain(paint(text, language))).toBe(text)
  })

  test('keeps every character of the published outputs', async () => {
    const texts = await Promise.all(published.map((file) => Bun.file(join(evidence, file)).text()))
    const changed = texts.flatMap((text, index) => {
      const language = languages[index % languages.length] ?? 'text'
      return plain(paint(text, language)) === text ? [] : [`${published[index]} as ${language}`]
    })
    expect(changed).toEqual([])
  }, 60_000)

  test('escapes what it draws', () => {
    const html = renderToStaticMarkup(createElement(Code, { of: paint('<img src=x onerror="a()">', 'html') }))
    expect(html).not.toContain('<img')
    expect(html).toContain('&lt;img')
  })

  test('is left plain above the limit, and still marks what was lost', () => {
    const long = 'def f(): return 1\n'.repeat(COLOUR_LIMIT / 10)
    expect(coloured(paint(long, 'python'))).toEqual([])
    expect(coloured(paint([{ text: long }, { text: 'name', lost: ['rtk'] }], 'python', 'rtk'))).toEqual([
      ['X', 'name'],
    ])
  })

  test('marks what one arm lost over the colours, and nothing for another arm', () => {
    const source = [{ text: 'src/app.py:12:' }, { text: 'session', lost: ['rtk'] }, { text: ' = 1' }]
    expect(coloured(paint(source, 'grep', 'rtk'))).toContainEqual(['X', 'session'])
    expect(coloured(paint(source, 'grep', 'raw')).map(([kind]) => kind)).not.toContain('X')
  })
})

describe('the colours', () => {
  test('tell the program, its flags, paths, numbers, strings and comments of a command', () => {
    expect(
      coloured(paint('cd /inputs/x && git log --stat -n 10 | grep "fix" src/app.py # why', 'shell')),
    ).toEqual([
      ['p', 'cd'],
      ['a', '/inputs/x'],
      ['o', '&&'],
      ['p', 'git'],
      ['p', 'log'],
      ['f', '--stat'],
      ['f', '-n'],
      ['n', '10'],
      ['o', '|'],
      ['p', 'grep'],
      ['s', '"fix"'],
      ['a', 'src/app.py'],
      ['c', '# why'],
    ])
  })

  test('tell the file and the line of a match', () => {
    expect(coloured(paint('src/flask/app.py:39:from .globals import session', 'grep'))).toEqual([
      ['a', 'src/flask/app.py'],
      ['l', '39'],
    ])
  })

  test('tell added and removed lines of a diff apart', () => {
    expect(coloured(paint('@@ -1 +1 @@\n-old\n+new', 'git'))).toEqual([
      ['l', '@@ -1 +1 @@'],
      ['d', '-old'],
      ['i', '+new'],
    ])
  })

  test('tell the test, the place and the error of a report', () => {
    const found = coloured(
      paint('tests/test_a.py:7: AssertionError\nFAILED tests/test_a.py::test_td', 'tests'),
    )
    expect(found).toContainEqual(['a', 'tests/test_a.py'])
    expect(found).toContainEqual(['l', '7'])
    expect(found).toContainEqual(['k', 'AssertionError'])
    expect(found).toContainEqual(['p', '::test_td'])
  })

  test('tell keys from strings in JSON and in TOON', () => {
    expect(coloured(paint('{"a": "b", "c": 1}', 'json'))).toEqual([
      ['k', '"a"'],
      ['s', '"b"'],
      ['k', '"c"'],
      ['n', '1'],
    ])
    expect(coloured(paint('[2]{x,y}:\nnodes[1]{name}:\n  name: flare', 'data'))).toContainEqual(['k', 'name'])
  })

  test('tell keys and tables of a TOML file', () => {
    expect(coloured(paint('[project]\nname = "Flask"', 'data'))).toEqual([
      ['k', '[project]'],
      ['k', 'name'],
      ['s', '"Flask"'],
    ])
  })

  test('take a file pattern for a path', () => {
    expect(coloured(paint('grep -n x src/*.py', 'shell'))).toContainEqual(['a', 'src/*.py'])
  })

  test('join lines of segments without losing a mark', () => {
    const lines = [[{ text: 'a' }], [{ text: 'b', lost: ['rtk'] }]]
    const painted = paint(lines, 'text', 'rtk')
    expect([plain(painted), coloured(painted)]).toEqual(['a\nb', [['X', 'b']]])
  })

  test('follow the command that printed the text', () => {
    expect(languageFor('git diff HEAD~1')).toBe('git')
    expect(languageFor('grep -rn session src')).toBe('grep')
    expect(languageFor('cat src/flask/app.py')).toBe('python')
    expect(languageFor('cat {file}', 'anscombe.json')).toBe('json')
    expect(languageFor('pytest -q')).toBe('tests')
    expect(languageFor('echo hi')).toBe('text')
  })
})
