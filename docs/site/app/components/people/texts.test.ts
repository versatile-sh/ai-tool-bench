import { describe, expect, test } from 'bun:test'
import { notesOf } from './texts.ts'

describe('what the judge wrote down', () => {
  test('reads the words that are left and the facts that were lost', () => {
    const { left, lost, added } = notesOf(
      'LEFT label.md: crucial\nLOST height.go: never the other way round\n',
    )
    expect(left).toEqual([{ file: 'label.md', name: 'crucial' }])
    expect(lost).toEqual([{ file: 'height.go', name: 'never the other way round' }])
    expect(added).toEqual([])
  })
})
