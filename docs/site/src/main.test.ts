import { describe, expect, test } from 'bun:test'
import { filters, withoutLastSlash } from './main.ts'

const leads = (path: string): string => {
  const url = new URL(`https://bench.versatile.sh${path}`)
  return withoutLastSlash(url, decodeURIComponent(url.pathname))
}

const kept = (query: string): string => filters(new URLSearchParams(query))

describe('the part of an address that a page is rendered and kept by', () => {
  test('holds the order and the side of a table, so that a link shows the same view without scripts', () => {
    expect(kept('side=grep-definitions&sort=right-back')).toBe('?sort=right-back&side=grep-definitions')
    expect(kept('sort-rtk-git-diff=lost&sort-rtk-git-diff-side=does-nothing')).toBe(
      '?sort-rtk-git-diff=lost&sort-rtk-git-diff-side=does-nothing',
    )
  })

  test('drops what no page reads, and what could not be a word of ours', () => {
    expect(kept('utm=1&sort=<b>&side=')).toBe('')
  })

  test('keeps only a few second tables, so that nobody fills the memory with made-up ones', () => {
    const many = Array.from({ length: 9 }, (_, at) => `sort-${at}=price`).join('&')
    expect(kept(many).split('&')).toHaveLength(4)
  })
})

describe('an address with a slash at its end', () => {
  test('leads to the same page without it, and keeps the question', () => {
    expect(leads('/pt-br/ai/rtk/')).toBe('https://bench.versatile.sh/pt-br/ai/rtk')
    expect(leads('/ai/rtk//?sort=price')).toBe('https://bench.versatile.sh/ai/rtk?sort=price')
    expect(leads('//')).toBe('https://bench.versatile.sh/')
  })

  test('never leads away from this site', () => {
    for (const path of [
      '//elsewhere.example/',
      '/%2Felsewhere.example/',
      '/%2F%2Felsewhere.example%2F',
      '/%5Celsewhere.example/',
    ])
      expect(new URL(leads(path)).host, path).toBe('bench.versatile.sh')
  })
})
