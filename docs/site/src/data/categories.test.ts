import { describe, expect, test } from 'bun:test'
import { suites } from '../suites.ts'

describe('the categories of a suite', () => {
  for (const suite of suites) {
    test(`hold every tool of ${suite.id} once`, () => {
      const listed = suite.categories.flatMap((category) => category.tools)

      const tools = Object.keys(suite.tools).filter((tool) => !suite.instrument.includes(tool))

      expect(listed.toSorted()).toEqual(tools.toSorted())
    })

    test(`give the larger test only to tools that ${suite.id} plans to test`, () => {
      expect(suite.pairs.larger.tools.filter((tool) => !suite.planned.includes(tool))).toEqual([])
    })

    test(`await only tools of ${suite.id}`, () => {
      expect(Object.keys(suite.awaited).filter((tool) => !suite.tools[tool])).toEqual([])
    })
  }
})
