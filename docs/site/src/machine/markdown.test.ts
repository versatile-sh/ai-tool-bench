import { describe, expect, test } from 'bun:test'
import { toMarkdown } from './markdown.ts'

const body = (inside: string): string =>
  toMarkdown(
    `<html lang="en"><head><title>T</title></head><body><main>${inside}</main></body></html>`,
    () => [],
  )
    .split('---\n')
    .slice(1)
    .join('---\n')
    .replace(/^---\n+/, '')
    .trim()

describe('a rendered page as Markdown', () => {
  test('keeps headings, paragraphs, lists and links that lead to Markdown', () => {
    expect(body('<h2>Tests</h2><p>See <a href="/ai/rtk">rtk</a>.</p><ul><li>One</li><li>Two</li></ul>')).toBe(
      '## Tests\n\nSee [rtk](/ai/rtk.md).\n\n- One\n- Two',
    )
  })

  test('writes a table with one line for each row and keeps a sign that would break it', () => {
    expect(
      body(
        '<table><thead><tr><th>A</th><th>B</th></tr></thead><tbody><tr><td>a|b</td><td>2</td></tr></tbody></table>',
      ),
    ).toBe('| A | B |\n| --- | --- |\n| a\\|b | 2 |')
  })

  test('gives a heading in a step a line of its own, with the rest of the step under it', () => {
    expect(body('<ol><li><h3>First</h3><p>One.</p></li><li><h3>Second</h3><p>Two.</p></li></ol>')).toBe(
      '1. ### First\n\n   One.\n2. ### Second\n\n   Two.',
    )
  })

  test('names the sides of a list with two values for each term', () => {
    const list =
      '<dl><div aria-hidden="true"><dt></dt><dd>Without</dd><dd>With</dd></div><div><dt>Median</dt><dd>9</dd><dd>4</dd></div></dl>'

    expect(body(list)).toBe('|  | Without | With |\n| --- | --- | --- |\n| Median | 9 | 4 |')
  })

  test('puts a sign between words that only their place keeps apart on the page', () => {
    expect(body('<p><b>-19%</b><span>Not proven</span></p>')).toBe('-19% · Not proven')
    expect(body('<p><b>1,533</b> of <b>2,000</b></p>')).toBe('1,533 of 2,000')
    expect(body('<p><b>98</b>%</p>')).toBe('98%')
    expect(body('<p><b>21 names,</b><b>3 lines</b></p>')).toBe('21 names, 3 lines')
  })

  test('joins a sign with a number and keeps it apart from a word', () => {
    expect(body('<p><span>-</span><b>13%</b> <span>US$</span><b>0.105</b></p>')).toBe('-13% US$0.105')
    expect(body('<p><b>Price, $</b><span>without 0.158</span></p>')).toBe('Price, $ · without 0.158')
  })

  test('keeps a quotation between its marks, which only the browser draws on the page', () => {
    expect(body('<p><span>multer</span><q lang="en">why one by one</q></p>')).toBe('multer “why one by one”')
  })

  test('makes no link out of the signs that a quoted text holds', () => {
    expect(body('<p>See [UPGRADE.md](UPGRADE.md) and <mark>![a</mark>](b.png).</p>')).toBe(
      'See [UPGRADE.md]\\(UPGRADE.md) and ![a]\\(b.png).',
    )
    expect(body('<p><a href="/ai">[1](a.md)</a></p>')).toBe('[[1]\\(a.md)](/ai.md)')
  })

  test('leaves out what a reader cannot see and what only a click can use', () => {
    expect(
      body(
        '<p>Seen<i aria-hidden="true">x</i></p><button>Copy</button><p hidden>y</p><div data-unwritten="true">z</div>',
      ),
    ).toBe('Seen')
  })

  test('writes a part once that stands on the page for a wide and for a narrow screen', () => {
    expect(
      body(
        '<ul><li>1</li><li data-only="wide">2</li></ul><p><b data-only="wide">1 more</b><b data-only="narrow">2 more</b></p><ul><li data-only="narrow">2</li><li>3</li></ul>',
      ),
    ).toBe('- 1\n- 2\n\n1 more\n\n- 3')
  })

  test('writes the name of a group that the page shows only as the choice of it', () => {
    expect(body('<div role="group" aria-label="Price"><p>$0.098</p></div>')).toBe('**Price**\n\n$0.098')
    expect(body('<div role="group"><p>$0.098</p></div>')).toBe('$0.098')
  })

  test('quotes the text of a tool as it is, also when it holds a fence', () => {
    expect(body('<pre>a &lt;b&gt;\n```\n# no heading</pre>')).toBe('````text\na <b>\n```\n# no heading\n````')
  })

  test('says its name and its address first, readable for a program', () => {
    const text = toMarkdown(
      '<html lang="pt-BR"><title>rtk: provas</title><main></main></html>',
      ({ title, language }) => [
        ['title', title],
        ['language', language],
        ['data', undefined],
      ],
    )

    expect(text).toStartWith('---\ntitle: "rtk: provas"\nlanguage: "pt-BR"\n---\n')
  })
})
