import { useState, type KeyboardEvent, type PointerEvent } from 'react'
import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { CommandLine, Ink } from '../../figures/code.tsx'
import { LOST } from '../../figures/painted.ts'
import { vars } from '../../kit/cx.ts'
import { Badge } from '../../kit/marks.tsx'
import { Facts } from '../../kit/page.tsx'
import { Segmented } from '../../kit/segmented.tsx'
import { Count } from '../../kit/swap.tsx'
import { displayTool } from '../bench.tsx'
import { Roll } from '../roll.tsx'
import { filledBy } from '../scales.ts'
import { useLanguage } from '../use-language.ts'
import type { LensExample, LensRow } from './data.server.ts'
import './lens.css'

/** So many facts are shown one by one as beads; more of them are one roll. */
const BEADS = 24

/** Puts the line on top of the row under it, and again when the rows change their height. Give it as `ref`. */
const standsOn =
  (above: number) =>
  (line: HTMLDivElement | null): (() => void) | undefined => {
    const rows = line?.previousElementSibling
    if (!line || !(rows instanceof HTMLElement)) return undefined
    const watcher = new ResizeObserver(() => {
      const row = rows.children.item(above)
      const top = row instanceof HTMLElement ? row.offsetTop : rows.offsetTop + rows.offsetHeight
      line.style.translate = `0 ${top}px`
    })
    watcher.observe(rows)
    return () => watcher.disconnect()
  }

const ruled = (text: string): true | undefined => /([-=_])\1{5}/.test(text) || undefined

const reallyLost = (row: LensRow): boolean =>
  row.facts[1] < row.facts[0] || (!row.now && (row.was?.runs.includes(LOST) ?? false))

/** One row: under the line the text as it was, above it what the tool leaves. */
function Row({ row, after, edge }: { row: LensRow; after: boolean; edge: boolean }) {
  const { t, language } = useLanguage()
  const rest = row.was || row.now ? undefined : row.skipped
  const lost = row.facts[0] - row.facts[1]
  const broken = after && reallyLost(row)
  return (
    <li
      data-state={after ? 'after' : 'before'}
      data-cut={after ? row.cut : undefined}
      data-lost={broken || undefined}
      data-edge={edge || undefined}
      data-skip={(row.skipped && !rest) || undefined}
    >
      <span className="lr-no">{row.line ?? ''}</span>
      <span className="lr-text">
        {rest ? (
          <span className="lr-more">
            {t(`${int('en', rest)} more lines`, `mais ${int('pt-br', rest)} linhas`)}
          </span>
        ) : (
          <>
            {row.was && (
              <span className="lr-was" data-keep={!row.now || undefined} data-rule={ruled(row.was.text)}>
                <Ink of={row.was} />
              </span>
            )}
            {row.now && (
              <span className="lr-now" data-rule={ruled(row.now.text)}>
                <Ink of={row.now} />
              </span>
            )}
          </>
        )}
      </span>
      {broken && lost > 0 && (
        <Badge tone="bad">
          {row.was?.runs.includes(LOST)
            ? t(
                `${int(language, lost)} lost`,
                `${int(language, lost)} ${lost === 1 ? 'perdido' : 'perdidos'}`,
              )
            : t(
                `${int(language, lost)} lost above`,
                `${int(language, lost)} ${lost === 1 ? 'perdido' : 'perdidos'} acima`,
              )}
        </Badge>
      )}
    </li>
  )
}

const charsAt = (rows: LensRow[], above: number): number =>
  rows.reduce((sum, row, at) => sum + row.chars[at < above ? 1 : 0], 0)

const factsAt = (rows: LensRow[], wanted: number, above: number): number =>
  rows.slice(0, above).reduce((left, row) => left - (row.facts[0] - row.facts[1]), wanted)

/** What the AI reads as one long roll; the empty part of its groove is green, or amber where facts went with it. */
function Amount({ example, above }: { example: LensExample; above: number }) {
  const { t, language } = useLanguage()
  const { rows, characters, tokens, facts } = example
  const chars = charsAt(rows, above)
  const fewer = characters[0] - chars
  const left = facts && factsAt(rows, facts.wanted, above)
  const doubted = facts !== undefined && left !== undefined && left < facts.wanted
  const digits = (value: number): number => int(language, value).length
  return (
    <div className="lens-amount" style={vars({ '--wide': digits(Math.max(...characters)) })}>
      <p>
        <b>
          <Count>{int(language, chars)}</Count>
        </b>
        <span>{t('characters the AI reads', 'caracteres que a IA lê')}</span>
      </p>
      <p className="la-gone" data-none={fewer <= 0 || undefined} data-doubt={doubted || undefined}>
        <b>
          <Count>{int(language, Math.abs(fewer))}</Count>
        </b>
        <span>{fewer < 0 ? t('more', 'a mais') : t('fewer', 'a menos')}</span>
      </p>
      {facts && left !== undefined && (
        <p
          className="la-facts"
          data-lost={doubted || undefined}
          style={vars({ '--of': digits(facts.wanted) })}
        >
          <b>
            <Count>{int(language, left)}</Count>
            <small>/{int(language, facts.wanted)}</small>
          </b>
          <span>{t('facts kept', 'fatos mantidos')}</span>
          {facts.list.length > BEADS ? (
            <Roll share={left / facts.wanted} clay="pigment" />
          ) : (
            <span className="jb-marks" aria-hidden="true">
              {facts.list.map((fact, index) => (
                <span key={index} data-gone={(fact.lost && fact.row < above) || undefined} title={fact.text}>
                  <i className="k-bead" data-tone="pigment" />
                </span>
              ))}
            </span>
          )}
        </p>
      )}
      <p className="la-billed">
        {t('Billed:', 'Cobrado:')} {int(language, tokens[0])} → {int(language, tokens[1])} tokens
      </p>
      <span
        className="la-bar"
        data-longer={characters[1] > characters[0] || undefined}
        data-doubt={doubted || undefined}
        aria-hidden="true"
      >
        <Roll share={filledBy(chars, characters)} clay={above > 0 ? 'pigment' : 'block'} />
      </span>
    </div>
  )
}

const onGrip = (target: EventTarget): boolean =>
  target instanceof Element && target.closest('.lens-grip') !== null

/** Holds the pointer for the whole stage while the line follows it. A finger scrolls the page unless it is on the grip. */
const hold = (event: PointerEvent<HTMLDivElement>): void => {
  if (event.button !== 0 || (event.pointerType === 'touch' && !onGrip(event.target))) return
  event.preventDefault()
  event.currentTarget.setPointerCapture(event.pointerId)
}

const KEYS: Record<string, number> = {
  ArrowDown: 1,
  ArrowRight: 1,
  ArrowUp: -1,
  ArrowLeft: -1,
  PageDown: 5,
  PageUp: -5,
}

type Shown = 'without' | 'with' | ''

/**
 * The output of one real command, with a line that the reader moves between the text and what a tool leaves
 * of it. It opens with the tool applied and takes any `lensExample`.
 */
export function Lens({ example }: { example: LensExample }) {
  const { t, path } = useLanguage()
  const { rows, tool, facts, commands } = example
  const name = displayTool(tool)
  const count = rows.length
  const [above, setAbove] = useState(count)
  const shown: Shown = above === 0 ? 'without' : above === count ? 'with' : ''

  const go = (next: number) => setAbove(Math.max(0, Math.min(count, next)))

  const follow = (stage: HTMLElement, y: number) => {
    const items = [...stage.querySelectorAll('li')]
    go(items.filter((item) => item.getBoundingClientRect().top + item.clientHeight / 2 < y).length)
  }

  const key = (event: KeyboardEvent) => {
    const step = KEYS[event.key]
    const next = event.key === 'Home' ? 0 : event.key === 'End' ? count : step ? above + step : undefined
    if (next === undefined) return
    event.preventDefault()
    go(next)
  }

  const chars = charsAt(rows, above)
  const left = facts && factsAt(rows, facts.wanted, above)
  const spoken = [
    t(
      `${int('en', above)} of ${int('en', count)} rows pass through ${name}.`,
      `${int('pt-br', above)} de ${int('pt-br', count)} linhas passam pelo ${name}.`,
    ),
    t(`The AI reads ${int('en', chars)} characters.`, `A IA lê ${int('pt-br', chars)} caracteres.`),
    facts && left !== undefined
      ? t(
          `${int('en', left)} of ${int('en', facts.wanted)} facts are kept.`,
          `${int('pt-br', left)} de ${int('pt-br', facts.wanted)} fatos continuam.`,
        )
      : '',
  ].join(' ')
  const lostNames = facts?.list
    .filter((fact) => fact.lost)
    .map((fact) => fact.text)
    .join(', ')

  return (
    <div className="lens" data-tool={tool}>
      <Facts
        items={[
          [
            <span key="with" data-active={above > 0 || undefined}>
              {t(`With ${name}`, `Com ${name}`)}
            </span>,
            <CommandLine key="with" of={commands[1]} />,
          ],
          [
            <span key="without" data-active={above < count || undefined}>
              {t('Without', 'Sem')}
            </span>,
            <CommandLine key="without" of={commands[0]} />,
          ],
        ]}
      />
      <Amount example={example} above={above} />
      <div
        className="lens-stage"
        onPointerDown={hold}
        onPointerMove={({ currentTarget, pointerId, clientY }) => {
          if (currentTarget.hasPointerCapture(pointerId)) follow(currentTarget, clientY)
        }}
        onClick={({ currentTarget, target, clientY }) => {
          if (!onGrip(target)) follow(currentTarget, clientY)
        }}
      >
        <ol className="lens-rows" aria-hidden="true">
          {rows.map((row, index) => (
            <Row key={index} row={row} after={index < above} edge={index === above} />
          ))}
        </ol>
        <div className="lens-line" ref={standsOn(above)}>
          <div
            className="lens-grip k-slab"
            data-tone="block"
            role="slider"
            tabIndex={0}
            aria-orientation="vertical"
            aria-label={t(
              `Line: above it, the text goes through ${name}`,
              `Linha: acima dela, o texto passa pelo ${name}`,
            )}
            aria-valuemin={0}
            aria-valuemax={count}
            aria-valuenow={above}
            aria-valuetext={spoken}
            onKeyDown={key}
          >
            <svg viewBox="0 0 16 16" aria-hidden="true" focusable="false">
              <path d="m4.5 6 3.5-3.5L11.5 6M4.5 10 8 13.5l3.5-3.5" />
            </svg>
            <span aria-hidden="true">{t('drag', 'arraste')}</span>
          </div>
        </div>
      </div>
      <p className="p-hidden">
        {lostNames
          ? t(`Lost with ${name}: ${lostNames}.`, `Perdido com ${name}: ${lostNames}.`)
          : t('Nothing the test looks for is lost here.', 'Aqui não se perde nada do que o teste procura.')}
      </p>
      <p className="lens-key">
        <span data-key="gone">{t('a fact is lost', 'um fato se perdeu')}</span>
        <span data-key="moved">{t('cut, no fact lost', 'cortado, sem perder fato')}</span>
        <span>{t('A fact is something the test looks for.', 'Um fato é algo que o teste procura.')}</span>
      </p>
      <div className="lens-foot">
        <Segmented<Shown>
          label={t('Show', 'Mostrar')}
          choices={[
            { value: 'without', label: t('Without', 'Sem') },
            { value: 'with', label: t(`With ${name}`, `Com ${name}`) },
          ]}
          value={shown}
          onChange={(side) => go(side === 'with' ? count : 0)}
        />
        <Link className="k-link" to={path(example.href)}>
          {t('Both whole texts', 'Os dois textos inteiros')}
        </Link>
      </div>
    </div>
  )
}
