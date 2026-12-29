import type { KeyboardEvent } from 'react'
import { Link } from 'react-router'
import { Dot, placeIn, Ruler, styleOf, Verdict } from '../../kit/figures.tsx'
import { Bold } from '../../kit/marks.tsx'
import { Phosphor } from '../../kit/phosphor.tsx'
import { ToolMark, toolName } from '../../kit/tools.tsx'
import { WITH_CATCH, type Tone } from '../../../src/data/tone.ts'
import { whyOf } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Tool } from './data.server.ts'
import { briefOf, Reading } from './reading.tsx'
import type { Picking } from './use-pick.ts'
import { figureOf, hasVerdict, leanWords, verdictWord } from './words.ts'

/** The narrowest width in pixels at which the ruler lies flat; labels are kept apart at this width. */
const FLAT = 832

const SPILL = 48

const GAP = 10

/** Heights in pixels of the flat ruler at a root size of 16 px; landing.css gives the parts the same ones. */
const TALL = { label: 72, drop: 56, ruler: 14, middle: 130, under: 40 }

/** One row of a label and the room above it; a label without the last row lets its line begin higher. */
const ROW = 23

const ZERO_LINE = TALL.label + TALL.drop + TALL.ruler / 2

const UNDER_TOP = TALL.label + TALL.drop + TALL.middle + TALL.under

export type Spot = { label: number; side: 'top' | 'bottom' }

/**
 * Gives each label a side of the ruler and a place across it, so that no label covers another one and no line
 * runs through a label. The points come in the order of their place.
 */
export function placed(points: { x: number; width: number }[], wide = FLAT): Spot[] {
  const total = points.reduce((sum, { width }) => sum + width + GAP, 0)
  const both = total > wide + 2 * SPILL
  const spots = points.map(({ x, width }, index) => {
    const side: Spot['side'] = both && index % 2 === 1 ? 'bottom' : 'top'
    return { side, centre: (x / 100) * wide, width }
  })
  for (const side of ['top', 'bottom'] as const) {
    const own = spots.filter((spot) => spot.side === side)
    const room = wide + 2 * SPILL
    if (own.reduce((sum, { width }) => sum + width + GAP, -GAP) > room) {
      for (const [index, spot] of own.entries()) spot.centre = ((index + 0.5) * room) / own.length - SPILL
      continue
    }
    let edge = -SPILL
    for (const spot of own) {
      spot.centre = Math.max(spot.centre, edge + spot.width / 2)
      edge = spot.centre + spot.width / 2 + GAP
    }
    edge = wide + SPILL
    for (const spot of own.toReversed()) {
      spot.centre = Math.min(spot.centre, edge - spot.width / 2)
      edge = spot.centre - spot.width / 2 - GAP
    }
  }
  return spots.map(({ centre, side }) => ({ label: Math.round((10_000 * centre) / wide) / 100, side }))
}

/** The ends of the ruler: the furthest tool on each side and some room, never less than half as much again. */
export function endsOf(changes: number[]): [from: number, to: number] {
  const low = Math.min(0, ...changes)
  const high = Math.max(0, ...changes)
  return [Math.min(-50, Math.floor(low / 10) * 10 - 10), Math.max(50, Math.ceil(high / 10) * 10 + 10)]
}

/** The line from a label to its point, in the box of the leaders. */
function leader(side: Spot['side'], label: number, at: number, rows: 2 | 3): string {
  const [start, end] = side === 'top' ? [TALL.label - (3 - rows) * ROW, ZERO_LINE] : [UNDER_TOP, ZERO_LINE]
  const middle = (start + end) / 2
  return `M${label} ${start}C${label} ${middle} ${at} ${middle} ${at} ${end}`
}

/** The arrow keys walk from mark to mark along the ruler; Escape lets go of the choice. */
function walk(event: KeyboardEvent<HTMLElement>, letGo: () => void) {
  if (event.key === 'Escape') letGo()
  const step = { ArrowLeft: -1, ArrowRight: 1 }[event.key]
  if (!step) return
  const marks = [...event.currentTarget.querySelectorAll<HTMLElement>('a[data-mark]')]
  const from = marks.findIndex((mark) => mark === event.target)
  const next = marks[from + step]
  if (from === -1 || !next) return
  event.preventDefault()
  next.focus()
}

function Needle() {
  return (
    <svg viewBox="0 0 10 16" aria-hidden="true" focusable="false">
      <path d="M1.6 11.5 4.2 1.1a.82.82 0 0 1 1.6 0L8.4 11.5a3.5 3.5 0 1 1-6.8 0Z" />
    </svg>
  )
}

/** The right answers of a tool and of the same jobs without it, where both did equally many. */
function rightIn(rows: Tool['rows']): { without: number; own: number } | undefined {
  const [without, own] = rows.find(({ id }) => id === 'right')?.sides ?? []
  return without && own && without.of === own.of ? { without: without.value, own: own.value } : undefined
}

type Named = { tool: string; href: string; tone?: Tone; note?: string }

type Grouped = { label: string; names: Named[]; pick: Picking; atZero?: boolean }

/** Tools that share one thing to say, as a row of names; on the flat ruler the zero mark says it for them. */
function Group({ label, names, pick, atZero }: Grouped) {
  const { path } = useLanguage()
  if (names.length === 0) return null
  return (
    <div className="lp-group" data-zero={atZero || undefined}>
      <p>{label}</p>
      <ul>
        {names.map(({ tool, href, tone = 'none', note }) => (
          <li key={tool}>
            <Link
              to={path(href)}
              data-mark
              data-picked={pick.picked === tool || undefined}
              {...pick.on(tool)}
            >
              <Dot tone={tone} />
              <ToolMark tool={tool} />
              {toolName(tool)}
              {note && <small>{note}</small>}
            </Link>
          </li>
        ))}
      </ul>
    </div>
  )
}

/**
 * Every tool with a verdict at its place on one ruler of the price of a whole job; the ones without a clear change
 * stand together at zero.
 */
export function Board({ tools, waiting, pick }: { tools: Tool[]; waiting: string[]; pick: Picking }) {
  const { language, t, path } = useLanguage()
  const ranked = tools
    .filter(({ tone }) => hasVerdict(tone))
    .map((one) => Object.assign({ why: whyOf(language, one.answer, rightIn(one.rows)) }, one))
    .toSorted((a, b) => a.answer.change - b.answer.change)
  const rest = tools.filter(({ tone, once }) => !hasVerdict(tone) && !once)
  const [from, to] = endsOf(ranked.map(({ answer }) => answer.change))
  const place = placeIn(from, to)
  const ats = ranked.map(({ answer }) => place(answer.change))
  const widths = ranked.map(
    ({ tool, answer, why = '' }) =>
      Math.max(
        toolName(tool).length * 8.4 + 22,
        figureOf(language, answer).length * 7.8 + 18,
        why.length * 6.6,
        110,
      ) + 8,
  )
  const spots = placed(ranked.map((_, index) => ({ x: ats[index] ?? 0, width: widths[index] ?? 0 })))
  const under = spots.some(({ side }) => side === 'bottom')
  const height = under ? UNDER_TOP + TALL.label : TALL.label + TALL.drop + TALL.middle
  const chosen = ranked.find(({ tool }) => tool === pick.picked)
  const found = tools.find(({ tool }) => tool === pick.picked)
  const known = found !== undefined || waiting.includes(pick.picked ?? '')
  const needle = chosen ? place(chosen.answer.change) : known ? place(0) : undefined
  const reading = <Reading picked={known ? pick.picked : undefined} tool={found} at={needle ?? place(0)} />
  return (
    <figure
      className="lp-board k-card"
      style={styleOf({ '--zero': `${place(0)}%` })}
      data-empty={ranked.length === 0 || undefined}
      data-picked={known || undefined}
      data-under={under || undefined}
      onKeyDown={(event) => walk(event, () => pick.pick(undefined))}
      aria-label={t(
        'Change in the price of one job with each tool',
        'Mudança no preço de uma tarefa com cada ferramenta',
      )}
    >
      <div className="lp-scale">
        <p className="lp-zero" aria-hidden="true">
          {rest.length > 0 ? t('No clear difference', 'Sem diferença clara') : t('no change', 'sem mudança')}
        </p>
        <ul className="lp-pins">
          <li className="lp-leaders" aria-hidden="true">
            <svg viewBox={`0 0 100 ${height}`} preserveAspectRatio="none" focusable="false">
              {ranked.map(({ tool, why }, index) => {
                const { label = 0, side = 'top' } = spots[index] ?? {}
                return (
                  <path
                    key={tool}
                    data-picked={pick.picked === tool || undefined}
                    d={leader(side, label, ats[index] ?? 0, why ? 3 : 2)}
                    vectorEffect="non-scaling-stroke"
                  />
                )
              })}
            </svg>
          </li>
          {ranked.map(({ tool, tone, catch: caught, answer, href, rows, why }, index) => (
            <li
              key={tool}
              data-side={spots[index]?.side}
              data-picked={pick.picked === tool || undefined}
              style={styleOf({ '--at': `${ats[index] ?? 0}%`, '--label': `${spots[index]?.label ?? 0}%` })}
            >
              <Link
                to={path(href)}
                data-mark
                data-picked={pick.picked === tool || undefined}
                aria-label={`${toolName(tool)}: ${[figureOf(language, answer), !caught && why].filter(Boolean).join(', ')}. ${verdictWord(language, answer)}.`}
                {...pick.on(tool)}
              >
                <span className="lp-tag">
                  <b>
                    <ToolMark tool={tool} />
                    {toolName(tool)}
                  </b>
                  <small data-tone={tone}>{figureOf(language, answer)}</small>
                  {caught && (
                    <em>
                      <Verdict tone="even">{WITH_CATCH[language]}</Verdict>
                    </em>
                  )}
                  {!caught && why && <em className="lp-why">{why}</em>}
                  <span className="lp-facts">
                    <Bold>{briefOf(language, rows)}</Bold>
                  </span>
                </span>
              </Link>
              <span className="lp-track" aria-hidden="true">
                <Dot tone={tone} />
              </span>
            </li>
          ))}
        </ul>
        <Ruler from={from} to={to} step={2} long={10} />
        <span
          className="lp-needle"
          aria-hidden="true"
          data-shown={needle !== undefined || undefined}
          style={styleOf({ '--to': `${needle ?? place(0)}%` })}
        >
          <Needle />
        </span>
        <p className="lp-ends" aria-hidden="true">
          <span>
            <Phosphor name="arrow-right" />
            {t('cheaper', 'mais barato')}
          </span>
          <span>
            {t('more expensive', 'mais caro')}
            <Phosphor name="arrow-right" />
          </span>
        </p>
        <div className="lp-slot lp-flat">{reading}</div>
      </div>
      <Group
        label={t('No clear difference', 'Sem diferença clara')}
        names={rest.map(({ tool, tone, href, answer }) => ({
          tool,
          tone,
          href,
          note: leanWords(language, answer),
        }))}
        pick={pick}
        atZero
      />
      <Group
        label={t(
          'Cheaper only with a pasted file or page, and the text loses something',
          'Mais barato só ao colar um arquivo ou uma página, e o texto perde algo',
        )}
        names={tools.flatMap(({ tool, href, tone, once }) =>
          once
            ? [
                {
                  tool,
                  href,
                  tone,
                  note: figureOf(language, { main: 'price', change: once.change }),
                },
              ]
            : [],
        )}
        pick={pick}
      />
      <Group
        label={t('Whole job not tested yet', 'Tarefa inteira ainda sem teste')}
        names={waiting.map((tool) => ({ tool, href: `/ai/${tool}` }))}
        pick={pick}
      />
      <div className="lp-slot lp-narrow">{reading}</div>
    </figure>
  )
}
