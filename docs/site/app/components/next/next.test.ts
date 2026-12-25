import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import { evalList } from '../../../src/data/evals.server.ts'
import type { LanguageId } from '../../../src/languages.ts'
import { toolNames } from '../../../src/machine/index.server.ts'
import { invented } from '../../../src/machine/invented.ts'
import { llms, llmsFull } from '../../../src/machine/llms.server.ts'
import { toMarkdown } from '../../../src/machine/markdown.ts'
import { trial } from '../../../src/machine/trial.ts'
import { dueOn, IN_TEST, NEXT, NO_RESULT, NOW, type Next } from '../../../src/next.ts'
import { homeData } from '../home/data.server.ts'
import { landingData } from '../landing/data.server.ts'
import { entries, waiting } from '../results/list.server.ts'
import { inTest, type InTest } from './data.server.ts'
import { TestedNow } from './next.tsx'

const LANGUAGES: LanguageId[] = ['en', 'pt-br']

/** While the day of this result is not over. */
const BEFORE = Date.parse('2030-05-01T12:00Z')

const entry = (name: string): Next => ({
  name,
  version: '1.2.3',
  licence: 'MIT',
  url: `https://example.com/${name}`,
  does: { en: 'Does something.', 'pt-br': 'Faz algo.' },
  asks: { en: 'Does it help?', 'pt-br': 'Ajuda?' },
  day: '2030-05-02',
})

const LIST = { tools: [entry('rtk'), entry('newcomer')], skills: ['unslop', 'how'] }

const planned = (name: string): string =>
  `[[evals]]\nskill = "poteto-pstack/${name}"\npromise = "p"\nnumber = "n"\ncase = "c"\njudge = "j"\nsecond = "s"\n`

const PLAN = {
  'skills/catalogue.json': JSON.stringify({
    collections: [{ id: 'poteto-pstack', author: 'Invented (poteto)', url: 'https://example.com/poteto' }],
  }),
  'skills/evals.toml': [...LIST.skills, ...NEXT.skills].map(planned).join(''),
}

const RESULTS = {
  ...invented({
    id: 'rtk-commands',
    wanted: [30, 30],
    sides: [
      { name: 'raw', role: 'baseline', values: [1000, 1000] },
      { name: 'rtk', role: 'candidate', values: [900, 900] },
    ],
  }),
  ...invented({
    id: 'skill-unslop',
    metric: 'overused words left in percent',
    wanted: [10, 10],
    sides: [
      { name: 'no-skill', role: 'baseline', values: [30, 30] },
      { name: 'plain-sentence', role: 'control', values: [30, 30] },
      { name: 'unslop', role: 'candidate', values: [20, 20] },
    ],
    more: { metric_specs: [{ name: 'overused words left in percent', field: 'left_pct' }] },
  }),
}

function rowIn(language: LanguageId, now: InTest): string {
  const Page = createRoutesStub([{ path: '*', Component: () => createElement(TestedNow, { inTest: now }) }])
  return renderToStaticMarkup(createElement(Page, { initialEntries: [language === 'en' ? '/' : '/pt-br'] }))
}

const namesOf = ({ tools, skills }: InTest): string[] => [...tools, ...skills].map(({ name }) => name)

describe('the list of what is being tested now', () => {
  describe('when nothing in it has a result', () => {
    const files = trial(PLAN)
    beforeAll(files.begin)
    afterAll(files.end)

    test('holds everything, each skill with its page', () => {
      const now = inTest(LIST, BEFORE)
      expect(namesOf(now)).toEqual(['rtk', 'newcomer', 'unslop', 'how'])
      expect(now.skills[0]?.href).toBe('/skills/poteto/unslop')
    })

    test('says the same on the page and in both texts for programs: in test, no result yet', () => {
      const now = inTest()
      expect(namesOf(now)).toEqual([...NEXT.tools.map(({ name }) => name), ...NEXT.skills])
      for (const language of LANGUAGES) {
        const page = toMarkdown(`<main>${rowIn(language, now)}</main>`, () => [])
        const texts = [llms(language), llmsFull(language)].map(
          (text) => text.split(`## ${NOW[language]}\n`)[1]?.split('\n## ')[0] ?? '',
        )
        for (const text of [page, ...texts])
          for (const { name, version, licence, url, does, asks } of now.tools)
            for (const said of [
              name,
              version,
              licence,
              url,
              does[language],
              asks?.[language] ?? '',
              IN_TEST[language],
            ])
              expect(text.toLowerCase()).toContain(said.toLowerCase())
        for (const text of texts)
          expect(text.split(NO_RESULT[language])).toHaveLength(
            now.tools.length + Math.sign(now.skills.length) + 1,
          )
        for (const name of namesOf(now))
          for (const text of [page, ...texts]) expect(text).toContain(`[${name}`)
      }
    })

    test('says neither a question nor a day for a tool whose test nobody planned yet', () => {
      const { asks: _, day: __, ...unplanned } = entry('unplanned')
      const now = inTest({ tools: [unplanned], skills: [] }, BEFORE)
      for (const language of LANGUAGES) {
        const text = toMarkdown(`<main>${rowIn(language, now)}</main>`, () => [])
        expect(text).toContain(` · ${IN_TEST[language]} · ${NO_RESULT[language]}`)
        expect(text).not.toMatch(/\?|\d\d?\/\d\d|result on/)
      }
    })

    test('has no colour of a result', () => {
      const tones = [...rowIn('en', inTest(LIST, BEFORE)).matchAll(/data-tone="([^"]*)"/g)].map(
        ([, tone]) => tone,
      )
      expect(new Set(tones)).toEqual(new Set(['none']))
    })
  })

  describe('when a tool and a skill in it have a result', () => {
    const files = trial({ ...PLAN, ...RESULTS })
    beforeAll(files.begin)
    afterAll(files.end)

    test('lets go of both by itself and keeps the others', () => {
      expect(evalList().map(({ tool }) => tool)).toEqual(['rtk'])
      expect(namesOf(inTest(LIST, BEFORE))).toEqual(['newcomer', 'how'])
      expect(namesOf(inTest({ tools: [entry('RTK')], skills: [] }, BEFORE))).toEqual([])
    })

    test('is no longer on the page when nothing is left in it', () => {
      const now = inTest({ tools: [entry('rtk')], skills: ['unslop'] }, BEFORE)
      expect(rowIn('en', now)).toBe('')
    })
  })
})

describe('a tool that is being tested now', () => {
  test('counts for nothing: not in the list of tools, not on the ruler and not among the ones of the site', () => {
    const { tools, waiting: open } = landingData()
    const counted = new Set([
      ...toolNames(),
      ...[...entries(), ...waiting(), ...tools].map(({ tool }) => tool),
      ...homeData().waiting,
      ...open,
    ])
    expect(inTest().tools.filter(({ name }) => counted.has(name))).toEqual([])
  })
})

describe('the day of a result', () => {
  test('is said only when somebody named it', () => {
    expect(dueOn(undefined, BEFORE)).toEqual(NO_RESULT)
  })

  test('is said in both languages until it is over, and then only that there is no result', () => {
    expect(dueOn('2030-05-02', BEFORE)).toEqual({ en: 'result on 2 May', 'pt-br': 'resultado em 02/05' })
    expect(dueOn('2030-05-02', Date.parse('2030-05-02T23:59Z')).en).toBe('result on 2 May')
    expect(dueOn('2030-05-02', Date.parse('2030-05-03T00:00Z'))).toEqual(NO_RESULT)
  })
})
