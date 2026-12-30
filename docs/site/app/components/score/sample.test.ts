import { describe, expect, setDefaultTimeout, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { MemoryRouter } from 'react-router'
import { evalList } from '../../../src/data/evals.server.ts'
import { paint } from '../../figures/paint.server.ts'
import { sampleOf, scoreOf, type Sample, type SampleSide } from './data.server.ts'
import { SamplePair } from './sample.tsx'

setDefaultTimeout(300_000)

const shown: SampleSide = { code: paint('kept line', 'shell'), value: 33, facts: 1 }
const reason = { en: 'holds the e-mail address of a person', 'pt-br': 'tem o e-mail de uma pessoa' }
const hidden: SampleSide = { value: 100, withheld: reason }

const drawn = (sample: Sample, at = '/'): string =>
  renderToStaticMarkup(
    createElement(
      MemoryRouter,
      { initialEntries: [at] },
      createElement(SamplePair, {
        sample,
        name: 'rtk',
        kept: 'facts',
        delta: { said: '-67%', tone: 'good' },
      }),
    ),
  )

describe('a row whose text is withheld', () => {
  test('says why, keeps both sizes and the difference and shows what the tool printed', () => {
    const html = drawn({ wanted: 2, without: hidden, with: shown })
    expect(html).toContain(
      'The text without rtk holds the e-mail address of a person, so it is not published.',
    )
    expect(html).toContain('100 tokens')
    expect(html).toContain('33 tokens')
    expect(html).toContain('-67%')
    expect(html).toContain('<pre class="k-code" aria-label="rtk">')
    expect(html).not.toContain('marked in the original')
  })

  test('says it in Portuguese on the Portuguese page', () => {
    const html = drawn({ without: hidden, with: shown }, '/pt-br')
    expect(html).toContain('O texto sem rtk tem o e-mail de uma pessoa, então não é publicado.')
  })

  test('says it once where neither text is published', () => {
    const html = drawn({ without: hidden, with: hidden })
    expect(html.match(/class="no-text"/g)).toHaveLength(1)
    expect(html).toContain('Neither text is published: each holds the e-mail address of a person.')
  })

  test('says nothing of the difference where both texts can be read', () => {
    expect(drawn({ without: shown, with: shown })).not.toContain('-67%')
  })
})

describe('a row that offers its texts', () => {
  test.each(evalList())('$tool $id: every one is answered when it is opened', (meta) => {
    const score = scoreOf(meta)
    const rows = [...(score?.proofs ?? []), ...(score?.beside ?? []).flatMap((one) => one.proofs)]
    const unanswered = rows.filter(({ pair }) => {
      if (!pair) return false
      const [, suite, tool, id, slug, , arm] = pair.split('/')
      return sampleOf(suite ?? '', tool ?? '', id ?? '', slug ?? '', arm ?? '') === undefined
    })
    expect(unanswered.map((row) => row.id)).toEqual([])
  })
})
