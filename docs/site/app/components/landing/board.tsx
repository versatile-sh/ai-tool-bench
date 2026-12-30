import type { KeyboardEvent } from 'react'
import { Link } from 'react-router'
import { Dot, placeIn, Verdict } from '../../figures/figures.tsx'
import { vars } from '../../kit/cx.ts'
import { ToolMark, toolName } from '../../figures/tools.tsx'
import { WITH_CATCH, type Tone } from '../../../src/data/tone.ts'
import { useLanguage } from '../use-language.ts'
import type { Tool } from './data.server.ts'
import { briefOf, reasonOf } from './reading.tsx'
import type { Picking } from './use-pick.ts'
import { figureOf, hasVerdict, leanWords, noteOf, verdictWord } from './words.ts'

/** The ends of the bars: the furthest tool on each side and some room, never less than a fifth. */
export function endsOf(changes: number[]): [from: number, to: number] {
  const low = Math.min(0, ...changes)
  const high = Math.max(0, ...changes)
  return [Math.min(-20, Math.floor(low / 10) * 10), Math.max(20, Math.ceil(high / 10) * 10)]
}

/** The arrow keys walk from mark to mark down the list; Escape lets go of the choice. */
function walk(event: KeyboardEvent<HTMLElement>, letGo: () => void) {
  if (event.key === 'Escape') letGo()
  const step = { ArrowUp: -1, ArrowDown: 1 }[event.key]
  if (!step) return
  const marks = [...event.currentTarget.querySelectorAll<HTMLElement>('a[data-mark]')]
  const from = marks.findIndex((mark) => mark === event.target)
  const next = marks[from + step]
  if (from === -1 || !next) return
  event.preventDefault()
  next.focus()
}

type Named = { tool: string; href: string; tone?: Tone; note?: string; more?: string }

type Grouped = { label: string; names: Named[]; pick: Picking }

/** Tools that share one thing to say, as a row of names. */
function Group({ label, names, pick }: Grouped) {
  const { path } = useLanguage()
  if (names.length === 0) return null
  return (
    <div className="lp-group">
      <p>{label}</p>
      <ul>
        {names.map(({ tool, href, tone = 'none', note, more }) => (
          <li key={tool}>
            <Link
              to={path(href)}
              title={more}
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

/** Every tool with a verdict, one row each from the cheapest to the most expensive; the others stand below by name. */
export function Board({
  tools,
  waiting,
  pick,
  shown,
}: {
  tools: Tool[]
  waiting: string[]
  pick: Picking
  /** The tool that the panel beside the list shows. */
  shown?: Tool | undefined
}) {
  const { language, t, path } = useLanguage()
  const ranked = tools
    .filter(({ tone }) => hasVerdict(tone))
    .map((one) => Object.assign({ why: reasonOf(language, one) }, one))
    .toSorted((a, b) => a.answer.change - b.answer.change)
  const rest = tools.filter(({ tone, once }) => !hasVerdict(tone) && !once)
  const [from, to] = endsOf(ranked.map(({ answer }) => answer.change))
  const place = placeIn(from, to)
  const more = ({ tool, answer, kept }: Tool) => noteOf(language, answer, kept[language], toolName(tool))
  return (
    <figure
      className="lp-board k-card"
      style={vars({ '--zero': `${place(0)}%` })}
      onKeyDown={(event) => walk(event, () => pick.pick(undefined))}
      aria-label={t(
        'Change in the price of one job with each tool',
        'Mudança no preço de uma tarefa com cada ferramenta',
      )}
    >
      <figcaption>
        {t('Price of the same job, with each tool', 'Preço da mesma tarefa, com cada ferramenta')}
      </figcaption>
      {ranked.length > 0 && (
        <>
          <p className="lp-ends" aria-hidden="true">
            <span>{t('cheaper', 'mais barato')}</span>
            <span>{t('more expensive', 'mais caro')}</span>
          </p>
          <ul className="lp-rows">
            {ranked.map((one) => {
              const { tool, tone, catch: caught, answer, href, rows, why } = one
              const at = place(answer.change)
              const facts = briefOf(language, rows)
              const said = [figureOf(language, answer), !caught && why, facts].filter(Boolean).join(', ')
              return (
                <li key={tool}>
                  <Link
                    to={path(href)}
                    title={more(one)}
                    data-mark
                    data-picked={shown?.tool === tool || undefined}
                    aria-label={`${toolName(tool)}: ${said}. ${verdictWord(language, answer)}.`}
                    {...pick.on(tool)}
                  >
                    <b>
                      <ToolMark tool={tool} />
                      {toolName(tool)}
                    </b>
                    <span className="lp-bar" aria-hidden="true">
                      <i
                        data-tone={tone}
                        style={vars({
                          '--from': `${Math.min(at, place(0))}%`,
                          '--long': `${Math.abs(at - place(0))}%`,
                        })}
                      />
                    </span>
                    <span className="lp-figure">
                      <small data-tone={tone}>{figureOf(language, answer)}</small>
                      {caught && <Verdict tone="even">{WITH_CATCH[language]}</Verdict>}
                      {!caught && why && <em>{why}</em>}
                    </span>
                    <span className="lp-facts">{facts}</span>
                  </Link>
                </li>
              )
            })}
          </ul>
        </>
      )}
      <Group
        label={t('No clear difference', 'Sem diferença clara')}
        names={rest.map((one) => ({
          tool: one.tool,
          tone: one.tone,
          href: one.href,
          note: leanWords(language, one.answer),
          more: more(one),
        }))}
        pick={pick}
      />
      <Group
        label={t(
          'Cheaper only with a pasted file or page, and the text loses something',
          'Mais barato só ao colar um arquivo ou uma página, e o texto perde algo',
        )}
        names={tools.flatMap(({ tool, href, tone, once }) =>
          once
            ? [{ tool, href, tone, note: figureOf(language, { main: 'price', change: once.change }) }]
            : [],
        )}
        pick={pick}
      />
      <Group
        label={t('Whole job not tested yet', 'Tarefa inteira ainda sem teste')}
        names={waiting.map((tool) => ({ tool, href: `/ai/${tool}` }))}
        pick={pick}
      />
    </figure>
  )
}
