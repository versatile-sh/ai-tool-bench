import { describe, expect, test } from 'bun:test'
import { TASKS } from '../i18n/asked.ts'
import { BRIEFS } from '../i18n/briefs.ts'
import { suites } from '../suites.ts'
import { briefFor } from './briefs.server.ts'
import { modelName } from './model-name.ts'
import { caseFiles, suiteData } from './store.server.ts'

const published = suites.flatMap((suite) => suiteData(suite).cases.map((entry) => entry.id))

const written = published.flatMap((id) => {
  const words = briefFor(id)
  if (!words) return []
  return (['question', 'how', 'shows', 'open'] as const).flatMap((part) =>
    (['en', 'pt-br'] as const).map((language) => ({
      where: `${id} ${part} ${language}`,
      part,
      text: words[part][language],
    })),
  )
})

describe('the short words of the tests', () => {
  test('exist for every case file, so a new result arrives with them', () => {
    const missing = suites.flatMap((suite) => caseFiles(suite).flatMap(([id]) => (id in BRIEFS ? [] : [id])))

    expect(missing).toEqual([])
  })

  test('come with the word for one example, which the verdict of a page needs', () => {
    const named = suites.flatMap((suite) =>
      Object.keys(suite.evals).filter((id) => !suite.instrument.includes(id) && suite.id === 'ai'),
    )

    expect(named.filter((id) => !(id in TASKS) && !id.startsWith('vxc-'))).toEqual([])
  })

  test('type no number, since every number comes from the data', () => {
    const typed = Object.entries(BRIEFS).flatMap(([id, brief]) =>
      Object.values(brief)
        .flatMap((words) => Object.values(words))
        .filter((text) => /\d/.test(text))
        .map((text) => `${id}: ${text}`),
    )

    expect(typed).toEqual([])
  })

  test('are filled in for every published case, with nothing left empty', () => {
    const broken = written.filter(({ text }) => !text || /[{}]|undefined| {2}|^[ ,]/.test(text))

    expect(written.length).toBe(published.length * 8)
    expect(broken).toEqual([])
  })

  test('never put two numbers side by side, also before a test has its result', () => {
    const values: Record<string, string> = { v: '1.2.3', model: 'Claude Sonnet 5.6', n: '13' }
    const filled = Object.values(BRIEFS).flatMap((brief) =>
      Object.values(brief)
        .flatMap((words) => Object.values(words))
        .map((text) => text.replace(/\{(\w+)\}/g, (_, name: string) => values[name] ?? '')),
    )

    expect(filled.filter((text) => /\d \d/.test(text))).toEqual([])
  })

  test('use no long dash and no plus or minus sign', () => {
    expect(written.filter(({ text }) => /[\u2013\u2014±]/.test(text))).toEqual([])
  })
})

describe('a model id', () => {
  test('is written as a person writes it', () => {
    expect(modelName('claude-haiku-5-5')).toBe('Claude Haiku 5.5')
    expect(modelName('claude-sonnet-4-20250514')).toBe('Claude Sonnet 4')
    expect(modelName('claude-opus-5-5, default effort')).toBe('Claude Opus 5.5')
    expect(modelName('DeepSeek V4 Pro')).toBe('DeepSeek V4 Pro')
    expect(modelName('claude-opus-5-5 at the effort xhigh; one side lets caveman choose')).toBe(
      'Claude Opus 5.5',
    )
    expect(modelName('gpt-6.2-astra')).toBe('GPT-6.2 Astra')
  })
})
