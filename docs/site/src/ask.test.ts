import { describe, expect, test } from 'bun:test'
import { questionFor } from './ask.ts'
import { languages } from './languages.ts'
import { pageOfMarkdown } from './machine/address.ts'

const addressIn = (question: string): string =>
  /https:\/\/bench\.versatile\.sh(\S*)/.exec(question)?.[1] ?? ''

describe('the question for the own AI of a reader', () => {
  test('about every tool leads to the map of the site, in its language', () => {
    expect(addressIn(questionFor('en'))).toBe('/llms.txt')
    expect(addressIn(questionFor('pt-br'))).toBe('/pt-br/llms.txt')
  })

  test('about one tool leads to its page as Markdown and names it', () => {
    for (const { id, prefix } of languages) {
      const question = questionFor(id, { name: 'rtk', page: '/ai/rtk' })
      expect(pageOfMarkdown(addressIn(question))).toBe(`${prefix}/ai/rtk`)
      expect(question).toContain(' rtk ')
    }
  })
})
