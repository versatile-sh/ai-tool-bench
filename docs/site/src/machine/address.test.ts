import { describe, expect, test } from 'bun:test'
import { dataOf, inMarkdown, markdownPath, pageOfMarkdown, wantsMarkdown } from './address.ts'

describe('the address of a page as Markdown', () => {
  test('leads back to the same page', () => {
    for (const page of ['/', '/pt-br', '/ai', '/ai/rtk/tests/rtk-scale', '/pt-br/vxc/edit'])
      expect(pageOfMarkdown(markdownPath(page))).toBe(page)
  })

  test('has a name for the first page of each language', () => {
    expect(markdownPath('/')).toBe('/index.md')
    expect(pageOfMarkdown('/pt-br/index.md')).toBe('/pt-br')
  })

  test('is nothing for an address without the ending', () => {
    expect(pageOfMarkdown('/ai/rtk')).toBeUndefined()
    expect(pageOfMarkdown('/.md')).toBeUndefined()
  })
})

describe('a link inside Markdown', () => {
  test('leads to Markdown for a page, with its query and its place', () => {
    expect(inMarkdown('/ai/rtk')).toBe('/ai/rtk.md')
    expect(inMarkdown('/ai/rtk?view=chart#proof')).toBe('/ai/rtk.md?view=chart#proof')
  })

  test('stays as it is for a file, a raw text, a place on the page and another site', () => {
    for (const href of [
      '/llms.txt',
      '/data/v1/index.json',
      '/ai/rtk/rtk-commands/git-log-20/raw/rtk',
      '#numbers',
      'https://github.com/rtk-ai/rtk',
    ])
      expect(inMarkdown(href)).toBe(href)
  })
})

describe('a reader', () => {
  test('gets Markdown when it names it at least as high as a page', () => {
    expect(wantsMarkdown('text/markdown')).toBe(true)
    expect(wantsMarkdown('text/markdown, text/html;q=0.9')).toBe(true)
    expect(wantsMarkdown('text/markdown, text/html, */*')).toBe(true)
  })

  test('gets the page when it does not name Markdown or wants it less', () => {
    expect(wantsMarkdown(null)).toBe(false)
    expect(wantsMarkdown('*/*')).toBe(false)
    expect(wantsMarkdown('text/html,application/xhtml+xml,*/*;q=0.8')).toBe(false)
    expect(wantsMarkdown('text/html, text/markdown;q=0.5')).toBe(false)
    expect(wantsMarkdown('text/markdown;q=0')).toBe(false)
  })
})

describe('the file with the numbers of a page', () => {
  test('is the one of its test, also for an example of it, in any language', () => {
    const file = '/data/v1/tests/rtk/rtk-commands.json'
    expect(dataOf('/ai/rtk/tests/rtk-commands')).toBe(file)
    expect(dataOf('/pt-br/ai/rtk/rtk-commands/git-log-20')).toBe(file)
  })

  test('is the one of its tool when the page is about no single test', () => {
    expect(dataOf('/ai/rtk/numbers')).toBe('/data/v1/tools/rtk.json')
    expect(dataOf('/pt-br/best')).toBe('/data/v1/best.json')
    expect(dataOf('/vxc/edit')).toBe('/data/v1/tools/vxc.json')
  })

  test('is the one of the skill on the page of a skill, in any language', () => {
    expect(dataOf('/skills/poteto/unslop')).toBe('/data/v1/skills/unslop.json')
    expect(dataOf('/pt-br/skills/poteto/unslop')).toBe('/data/v1/skills/unslop.json')
  })

  test('is missing for a page about several tools or skills', () => {
    for (const page of ['/', '/ai', '/ai/files', '/how/proof', '/skills', '/skills/poteto'])
      expect(dataOf(page)).toBeUndefined()
  })
})
