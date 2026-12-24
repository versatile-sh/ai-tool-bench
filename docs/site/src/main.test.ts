import { describe, expect, test } from 'bun:test'
import { filters } from './main.ts'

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
