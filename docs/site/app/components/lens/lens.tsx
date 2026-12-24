import {
  useEffect,
  useId,
  useRef,
  useState,
  useSyncExternalStore,
  type KeyboardEvent,
  type PointerEvent,
} from 'react'
import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { CommandLine, Ink } from '../../kit/index.tsx'
import { LOST } from '../../kit/painted.ts'
import { displayTool } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import { filledBy } from '../scales.ts'
import type { LensExample, LensRow } from './data.server.ts'
import './lens.css'

const never = () => () => {}

/** Whether the page runs its script: the still picture is what a reader without it gets. */
const useLive = (): boolean =>
  useSyncExternalStore(
    never,
    () => true,
    () => false,
  )

const NUDGE = { first: 1800, up: 60, top: 450, down: 120, rows: 5 }

/** Moves the line a few rows up and back, once, to show that it can be moved. */
function useNudge(on: boolean, end: number, move: (next: number) => void) {
  useEffect(() => {
    if (!on || matchMedia('(prefers-reduced-motion: reduce)').matches) return () => {}
    const turn = Math.max(0, end - NUDGE.rows)
    let at = end
    let way = -1
    let timer = 0
    const step = () => {
      at += way
      move(at)
      if (at === turn) way = 1
      if (at < end) timer = window.setTimeout(step, way < 0 ? NUDGE.up : at === turn ? NUDGE.top : NUDGE.down)
    }
    timer = window.setTimeout(step, NUDGE.first)
    return () => clearTimeout(timer)
  }, [on, end, move])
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
        <em>
          {row.was?.runs.includes(LOST)
            ? t(
                `${int(language, lost)} lost`,
                `${int(language, lost)} ${lost === 1 ? 'perdido' : 'perdidos'}`,
              )
            : t(
                `${int(language, lost)} lost above`,
                `${int(language, lost)} ${lost === 1 ? 'perdido' : 'perdidos'} acima`,
              )}
        </em>
      )}
    </li>
  )
}

const charsAt = (rows: LensRow[], above: number): number =>
  rows.reduce((sum, row, at) => sum + row.chars[at < above ? 1 : 0], 0)

const factsAt = (rows: LensRow[], wanted: number, above: number): number =>
  rows.slice(0, above).reduce((left, row) => left - (row.facts[0] - row.facts[1]), wanted)

/** The whole text as one long bar; what is no longer read is green, or amber where facts went with it. */
function Amount({ example, above }: { example: LensExample; above: number }) {
  const { t, language } = useLanguage()
  const { rows, characters, tokens, facts } = example
  const chars = charsAt(rows, above)
  const fewer = characters[0] - chars
  const left = facts && factsAt(rows, facts.wanted, above)
  const doubted = facts !== undefined && left !== undefined && left < facts.wanted
  return (
    <div className="lens-amount">
      <p className="la-read">
        <b>{int(language, chars)}</b>
        <span>{t('characters the AI reads', 'caracteres que a IA lê')}</span>
      </p>
      <p className="la-gone" data-none={fewer <= 0 || undefined} data-doubt={doubted || undefined}>
        <b>{int(language, Math.abs(fewer))}</b>
        <span>{fewer < 0 ? t('more', 'a mais') : t('fewer', 'a menos')}</span>
      </p>
      {facts && left !== undefined && (
        <p className="la-facts" data-lost={doubted || undefined}>
          <b>
            {int(language, left)}
            <small>/{int(language, facts.wanted)}</small>
          </b>
          <span>{t('facts kept', 'fatos mantidos')}</span>
          <span className="lens-pips" aria-hidden="true">
            {facts.list.map((fact, index) => (
              <i key={index} data-gone={(fact.lost && fact.row < above) || undefined} title={fact.text} />
            ))}
          </span>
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
        <i style={{ transform: `translateX(${filledBy(chars, characters) * 100}%)` }} />
      </span>
    </div>
  )
}

const onGrip = (target: EventTarget): boolean =>
  target instanceof Element && target.closest('.lens-grip') !== null

const KEYS: Record<string, number> = {
  ArrowDown: 1,
  ArrowRight: 1,
  ArrowUp: -1,
  ArrowLeft: -1,
  PageDown: 5,
  PageUp: -5,
}

/**
 * The output of one real command, with a line that the reader moves between the text and what a tool leaves
 * of it. It opens with the tool applied; `demo` nudges the line once. It takes any `lensExample`.
 */
export function Lens({ example, demo = false }: { example: LensExample; demo?: boolean }) {
  const { t, path } = useLanguage()
  const { rows, tool, facts, commands } = example
  const name = displayTool(tool)
  const count = rows.length
  const live = useLive()
  const flip = useId()
  const [above, setAbove] = useState(count)
  const [held, setHeld] = useState(false)
  const [seen, setSeen] = useState(false)
  const list = useRef<HTMLOListElement>(null)
  const line = useRef<HTMLDivElement>(null)
  const dragging = useRef(false)

  useNudge(demo && seen && !held, count, setAbove)

  useEffect(() => {
    const element = list.current
    if (!element) return () => {}
    const watcher = new IntersectionObserver(
      ([entry]) => {
        if (!entry?.isIntersecting) return
        setSeen(true)
        watcher.disconnect()
      },
      { threshold: 0.5 },
    )
    watcher.observe(element)
    return () => watcher.disconnect()
  }, [])

  useEffect(() => {
    const element = list.current
    if (!element) return () => {}
    const place = () => {
      const row = element.children.item(above)
      const top = row instanceof HTMLElement ? row.offsetTop : element.offsetTop + element.offsetHeight
      if (line.current) line.current.style.transform = `translateY(${top}px)`
    }
    place()
    const watcher = new ResizeObserver(place)
    watcher.observe(element)
    return () => watcher.disconnect()
  }, [above])

  const go = (next: number) => {
    setHeld(true)
    setAbove(Math.max(0, Math.min(count, next)))
  }

  const follow = (y: number) => {
    const items = [...(list.current?.children ?? [])]
    go(items.filter((item) => item.getBoundingClientRect().top + item.clientHeight / 2 < y).length)
  }

  const down = (event: PointerEvent<HTMLDivElement>) => {
    if (event.button !== 0 || (event.pointerType === 'touch' && !onGrip(event.target))) return
    event.preventDefault()
    event.currentTarget.setPointerCapture(event.pointerId)
    dragging.current = true
    setHeld(true)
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
    <div className="lens" data-tool={tool} data-live={live || undefined}>
      <dl className="lens-commands">
        <div data-side="with" data-active={above > 0 || undefined}>
          <dt>{t(`With ${name}`, `Com ${name}`)}</dt>
          <dd>
            <CommandLine of={commands[1]} />
          </dd>
        </div>
        <div data-side="without" data-active={above < count || undefined}>
          <dt>{t('Without', 'Sem')}</dt>
          <dd>
            <CommandLine of={commands[0]} />
          </dd>
        </div>
      </dl>
      <Amount example={example} above={above} />
      <div
        className="lens-stage"
        onPointerDown={down}
        onPointerMove={(event) => dragging.current && follow(event.clientY)}
        onPointerUp={() => (dragging.current = false)}
        onPointerCancel={() => (dragging.current = false)}
        onClick={(event) => {
          if (!onGrip(event.target)) follow(event.clientY)
        }}
      >
        <ol className="lens-rows" ref={list} aria-hidden="true">
          {rows.map((row, index) => (
            <Row key={index} row={row} after={index < above} edge={index === above} />
          ))}
        </ol>
        <div className="lens-line" ref={line}>
          <div
            className="lens-grip"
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
      <p className="lens-hidden">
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
        <fieldset className="lens-flip">
          <legend>{t('Show', 'Mostrar')}</legend>
          <label>
            <input type="radio" name={flip} value="without" checked={above === 0} onChange={() => go(0)} />
            {t('Without', 'Sem')}
          </label>
          <label>
            <input
              type="radio"
              name={flip}
              value="with"
              checked={above === count}
              onChange={() => go(count)}
            />
            {t(`With ${name}`, `Com ${name}`)}
          </label>
        </fieldset>
        <Link to={path(example.href)}>{t('Both whole texts', 'Os dois textos inteiros')}</Link>
      </div>
    </div>
  )
}
