import { describe, expect, test } from 'bun:test'
import { existsSync } from 'node:fs'
import { ASKED } from '../app/components/select/questions.tsx'
import { describedProgram, describedSite } from './described.ts'
import { EDGE_CACHE, edgeForever } from './headers.ts'
import { pageMeta } from './meta.ts'

const linksOf = (path: string, part?: string) =>
  pageMeta(path, 'A title.', 'About it.', part).flatMap((one) =>
    'rel' in one && one.rel !== undefined && one.type === undefined
      ? [[one.hrefLang ?? one.rel, one.href]]
      : [],
  )

describe('the head of a page', () => {
  test('names one official address and the same page in every language', () => {
    expect(linksOf('/pt-br/setsuzoku')).toEqual([
      ['canonical', 'https://bench.versatile.sh/pt-br/setsuzoku'],
      ['en', 'https://bench.versatile.sh/setsuzoku'],
      ['pt-BR', 'https://bench.versatile.sh/pt-br/setsuzoku'],
      ['x-default', 'https://bench.versatile.sh/setsuzoku'],
    ])
  })

  test('writes the address of the home as the sitemap does', () => {
    expect(linksOf('/')[0]).toEqual(['canonical', 'https://bench.versatile.sh'])
  })

  test('leads from one opened part to the whole page', () => {
    expect(linksOf('/best/data', '/best')[0]).toEqual(['canonical', 'https://bench.versatile.sh/best'])
  })

  test('carries the name of the site and a picture that is there', () => {
    expect(pageMeta('/', 'A title.', 'About it.')[0]).toEqual({ title: 'A title | Versatile Benchmark' })
    expect(existsSync(new URL('../public/share.png', import.meta.url))).toBe(true)
  })
})

describe('what search engines read about us', () => {
  test('holds every question of the page of our program with its answer', () => {
    const said = JSON.stringify(describedProgram('/pt-br/setsuzoku', 'Sobre', ASKED))

    expect(said.match(/"@type":"Question"/gu)).toHaveLength(ASKED.length)
    expect(said).toContain('O que ele faz?')
    expect(said).not.toContain('`')
    expect(JSON.stringify(describedSite('/'))).toContain('"@type":"WebSite"')
  })
})

test('the edge keeps a page until the next deploy', () => {
  expect(EDGE_CACHE).toBe('cloudflare-cdn-cache-control')
  expect(edgeForever).toBe('public, max-age=31536000')
})
