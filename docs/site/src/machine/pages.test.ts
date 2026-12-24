import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { evalList } from '../data/evals.server.ts'
import { languages } from '../languages.ts'
import { suites } from '../suites.ts'
import { datasetOf } from './dataset.server.ts'
import { full } from './origin.ts'
import { pages, robots, sitemap } from './pages.server.ts'

/** Every page is read here, also while other work keeps the computer busy. */
setDefaultTimeout(300_000)

const measured = evalList().filter(({ tool }) => !suites.some(({ own }) => own.includes(tool)))

describe('the sitemap', () => {
  test('names every page once, every tool and every test among them', () => {
    const all = pages()
    expect(new Set(all).size).toBe(all.length)
    expect(all).toEqual(expect.arrayContaining(measured.map(({ page }) => page)))
    expect(all).toEqual(expect.arrayContaining(['/', '/ai', '/ai/rtk', '/ai/caveman', '/how', '/skills']))
  })

  test('gives each page in every language beside its translation', () => {
    const map = sitemap()
    expect(map.match(/<loc>/g)).toHaveLength(pages().length * languages.length)
    expect(map).toContain(
      `<url><loc>${full('/pt-br/ai/rtk')}</loc><xhtml:link rel="alternate" hreflang="en" href="${full('/ai/rtk')}"/>`,
    )
  })
})

describe('robots.txt', () => {
  test('lets everybody in and closes nothing', () => {
    expect(robots()).toContain('User-agent: *\nAllow: /\n')
    expect(robots()).not.toMatch(/^Disallow/m)
  })

  test('names the readers of AI companies, the map for AIs and the sitemap', () => {
    for (const line of ['User-agent: GPTBot', 'User-agent: ClaudeBot', 'User-agent: PerplexityBot'])
      expect(robots()).toContain(line)
    expect(robots()).toContain(full('/llms.txt'))
    expect(robots()).toContain(`Sitemap: ${full('/sitemap.xml')}`)
  })
})

describe('the data set of a page', () => {
  test('stands on every page of a test, in its language, with the file of its numbers', () => {
    for (const { id, tool, page } of measured)
      for (const { prefix, tag } of languages) {
        const found: unknown = JSON.parse(datasetOf(`${prefix}${page}`) ?? 'null')
        expect(found).toMatchObject({
          '@type': 'Dataset',
          url: full(`${prefix}${page}`),
          inLanguage: tag,
          distribution: [{ contentUrl: full(`/data/v1/tests/${tool}/${id}.json`) }],
        })
      }
  })

  test('stands on no other page', () => {
    for (const page of ['/', '/ai', '/ai/rtk', '/ai/caveman', '/how', '/best'])
      expect(datasetOf(page)).toBeUndefined()
  })

  test('holds no rating and no review, and cannot end its own script', () => {
    for (const { page } of measured) {
      const text = datasetOf(page) ?? ''
      const types = [...text.matchAll(/"@type":"(\w+)"/g)].map(([, type]) => type)
      expect(new Set(types)).toEqual(new Set(['Dataset', 'Organization', 'DataDownload', 'DataCatalog']))
      expect(text).not.toContain('<')
    }
  })
})
