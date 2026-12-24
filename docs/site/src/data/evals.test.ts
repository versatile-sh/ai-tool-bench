import { describe, expect, test } from 'bun:test'
import { readFileSync } from 'node:fs'
import { join } from 'node:path'
import { dataRoot } from '../root.ts'
import { evalList } from './evals.server.ts'
import { jsonLines, revision } from './proof.server.ts'

const list = evalList()

const linesOf = (path: string): string[] => readFileSync(join(dataRoot(), path), 'utf8').split('\n')

describe('jsonLines', () => {
  const found = jsonLines('{\n "a": [\n  {"id": "x,}]"},\n  2\n ],\n "b/c": true\n}')

  test('gives the line of every value by its pointer', () => {
    expect([found.get('/a'), found.get('/a/0/id'), found.get('/a/1'), found.get('/b~1c')]).toEqual([
      2, 3, 4, 6,
    ])
  })
})

describe('revision', () => {
  test('takes a commit of the build and nothing else', () => {
    expect(revision({ BENCH_REVISION: '0123abcd' })).toBe('0123abcd')
    expect(revision({ BENCH_REVISION: '../x' })).toBe('main')
  })
})

describe('the eval list', () => {
  test('holds the evals of the repository', () => {
    expect(list.length).toBeGreaterThan(0)
  })

  for (const entry of list) {
    describe(entry.id, () => {
      test('says how it was run and who measured it', () => {
        expect([entry.judge, entry.quality, entry.runs, entry.model, entry.source.kind]).not.toContain(
          undefined,
        )
        expect(entry.replay[0]?.command).toEndWith(entry.id)
      })

      test('links its example to the line of that item in the result', () => {
        const { item, proof } = entry.example ?? { item: '', proof: undefined }
        const from = (proof?.line ?? 0) - 1
        expect(proof?.path).toBe(`results/${entry.id}.json`)
        expect(
          linesOf(proof?.path ?? '')
            .slice(from, from + 3)
            .join(),
        ).toContain(JSON.stringify(item))
      })

      test('links the numbers of every side to their place in the result', () => {
        for (const side of entry.sides) {
          expect(side.proof.path).toBe(`results/${entry.id}.json`)
          if (!side.proof.line) continue
          const from = (side.proof.line ?? 0) - 1
          const after = linesOf(side.proof.path).slice(from, from + 3)
          expect(after.join()).toContain(`"arm": ${JSON.stringify(side.arm)}`)
        }
      })
    })
  }
})
