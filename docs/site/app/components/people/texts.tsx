import { useState, type ReactNode } from 'react'
import { Link, useLocation, useNavigate, useNavigation, useSearchParams, type LinkProps } from 'react-router'
import { MEASURES } from '../../../src/data/measures.ts'
import { int } from '../../../src/format.ts'
import { easeHeight, Fold, State, Words } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import { SIDES, toneIn, type Job, type Measure, type Result, type SideId } from './result.ts'
import {
  changeWords,
  countWords,
  jobName,
  lostOf,
  shortOf,
  JOBS,
  SIDE_NAMES,
  TESTED,
  valueOf,
  WRITTEN,
} from './result-words.ts'
import type { Text } from './texts.server.ts'
import { alone, openedIn, searchOf, toggled, type Opened } from './address.ts'
import { countOver, type Line, type Page, type Stretch } from './texts.ts'

/** The address of one opened text, for a link from another place of the page. */
export const opening = (page: string, job: string) => ({
  pathname: page,
  search: `?text=${job}`,
  hash: `#text-${job}`,
})

type Go = Omit<LinkProps, 'to'> & { page: string; job: string; next: Opened }

/** A link that changes what is open. Its address names one text; a click keeps the other ones open as well. */
function Go({ page, job, next, ...rest }: Go) {
  const navigate = useNavigate()
  return (
    <Link
      {...rest}
      to={{ pathname: page, search: searchOf(alone(next, job)) }}
      onClick={(event) => {
        if (event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return
        event.preventDefault()
        void navigate({ pathname: page, search: searchOf(next) }, { preventScrollReset: true, replace: true })
      }}
    />
  )
}

function Row({ line: { runs, is } }: { line: Line }) {
  const inside = runs.map(({ text, over }, index) => (over ? <mark key={index}>{text}</mark> : text))
  if (is === 'code') return <code>{inside}</code>
  return is === 'head' ? <strong>{inside}</strong> : <p>{inside}</p>
}

const Lines = ({ of }: { of: Line[] }) => of.map((line, index) => <Row key={index} line={line} />)

function Part({ of }: { of: Stretch }) {
  const { t } = useLanguage()
  if (of.kind === 'gap')
    return <p className="sk-gap">{t('… the same on both sides', '… igual dos dois lados')}</p>
  if (of.kind === 'same')
    return (
      <div className="sk-pair" data-same>
        <div>
          <Lines of={of.lines} />
        </div>
        <div aria-hidden="true">
          <Lines of={of.lines} />
        </div>
      </div>
    )
  return (
    <div className="sk-pair">
      <div data-half="before">
        <small>{t('Before', 'Antes')}</small>
        <Lines of={of.before} />
      </div>
      <div data-half="after">
        <small>{t('After', 'Depois')}</small>
        <Lines of={of.after} />
      </div>
    </div>
  )
}

const Parts = ({ of }: { of: Page }) =>
  of.stretches.map((stretch, index) => <Part key={index} of={stretch} />)

function Pages({ pages, side, lost }: { pages: Page[]; side: SideId; lost: Set<string> }) {
  const { t, language } = useLanguage()
  const worst = pages.find(({ file }) => lost.has(file)) ?? pages[0]
  return (
    <div className="sk-pages" lang="en">
      <div className="sk-pair sk-pair-head" lang={language}>
        <h4>{t('Before', 'Antes')}</h4>
        <h4>{WRITTEN[side][language]}</h4>
      </div>
      {pages.length === 1 && worst ? (
        <Parts of={worst} />
      ) : (
        pages.map((page) => {
          const [before, after] = countOver(page)
          return (
            <Fold
              key={page.file}
              open={page === worst}
              title={<code>{page.file}</code>}
              side={
                <span className="sk-file" lang={language}>
                  {t('overused words', 'palavras batidas')} {int(language, before)} → {int(language, after)}
                </span>
              }
            >
              <Parts of={page} />
            </Fold>
          )
        })
      )}
    </div>
  )
}

function Turn({ label, children }: { label: string; children: ReactNode }) {
  return (
    <nav className="sk-turn" aria-label={label}>
      <span>{label}</span>
      {children}
    </nav>
  )
}

/** What the judge found in the text that is open: the facts that stayed or went, and the words that are left. */
function Judged({ text }: { text: Text }) {
  const { t, language } = useLanguage()
  const { counts, notes, facts, failed } = text
  const [kept, removed, counted] = [counts['kept'], counts['removed'], counts['left']]
  const wanted = kept && kept.of - notes.added.length
  const left = removed && removed.of - removed.right
  return (
    <div className="sk-judged">
      {kept && wanted !== undefined && (
        <State is={notes.lost.length > 0 ? 'bad' : 'good'}>
          {t(
            `${countWords(language, { right: kept.right, of: wanted })} facts kept`,
            `${countWords(language, { right: kept.right, of: wanted })} fatos mantidos`,
          )}
        </State>
      )}
      {removed && left !== undefined && (
        <State is={left > 0 ? 'even' : 'good'}>
          {t(
            `${countWords(language, { right: left, of: removed.of })} overused words left`,
            `sobram ${countWords(language, { right: left, of: removed.of })} palavras batidas`,
          )}
        </State>
      )}
      {!kept && (
        <State is={failed.length > 0 ? 'bad' : 'good'}>
          {failed.length > 0
            ? failed.map((check) => `${lostOf(check).short[language]}.`).join(' ')
            : t('Everything right', 'Tudo certo')}
        </State>
      )}
      {[
        [t('Lost', 'Perdido'), notes.lost],
        [t('Made up', 'Inventado'), notes.added],
      ].map(([name, list]) =>
        typeof name === 'string' && Array.isArray(list) && list.length > 0 ? (
          <p key={name}>
            <Words is="bad">{name}:</Words>{' '}
            {list
              .map((note) => (typeof note === 'string' ? note : `“${note.name}” (${note.file})`))
              .join(', ')}
          </p>
        ) : null,
      )}
      {counted && left !== undefined && counted.right !== left && notes.lost.length > 0 && (
        <p>
          {t(
            `It counts as ${countWords(language, counted)}: words taken out of a file that lost a fact earn nothing.`,
            `Conta como ${countWords(language, counted)}: num arquivo que perdeu um fato, tirar palavras não vale nada.`,
          )}
        </p>
      )}
      {facts && (
        <details className="sk-facts">
          <summary>{t('Every fact we looked for', 'Todos os fatos que procuramos')}</summary>
          <ul lang="en">
            {facts.map(({ file, name, shown, kept: stays }) => (
              <li key={`${file}: ${name}`}>
                <State is={stays ? 'good' : 'bad'}>{shown}</State>
              </li>
            ))}
          </ul>
        </details>
      )}
    </div>
  )
}

function Whole({ text, opened, page }: { text: Text; opened: Opened; page: string }) {
  const { t, language } = useLanguage()
  const { job, side, way, ways, asked, pages, notes } = text
  return (
    <div className="sk-text" ref={easeHeight}>
      <div className="sk-turns">
        <Turn label={t('Written by', 'Escrito por')}>
          {SIDES.map((one) => (
            <Go
              key={one}
              page={page}
              job={job}
              next={{ ...opened, side: one }}
              aria-current={one === side ? 'true' : undefined}
            >
              {SIDE_NAMES[one][language]}
            </Go>
          ))}
        </Turn>
        {ways.length > 1 && (
          <Turn label={t('Wording', 'Jeito de pedir')}>
            {ways.map(({ id, wrong }) => (
              <Go
                key={id}
                page={page}
                job={job}
                next={{ ...opened, ways: { ...opened.ways, [job]: id } }}
                aria-current={id === way ? 'true' : undefined}
                data-tone={wrong ? 'bad' : undefined}
                aria-label={wrong ? t(`${id}, went wrong`, `${id}, deu errado`) : undefined}
              >
                {id}
              </Go>
            ))}
          </Turn>
        )}
      </div>
      {asked && (
        <blockquote className="sk-asked" lang="en">
          {asked}
        </blockquote>
      )}
      <Judged text={text} />
      <Pages pages={pages} side={side} lost={new Set(notes.lost.map(({ file }) => file))} />
    </div>
  )
}

function Cell({ name, tone, children }: { name: string; tone?: string; children: ReactNode }) {
  return (
    <span data-tone={tone}>
      <i>{name}</i>
      {children}
    </span>
  )
}

function Item({
  skill,
  job,
  main,
  text,
  opened,
  page,
}: {
  skill: string
  job: Job
  main: Measure
  text?: Text
  opened: Opened
  page: string
}) {
  const { t, language } = useLanguage()
  const isOpen = opened.jobs.includes(job.id)
  const missed = job.failures.length > 0
  const shownOf = (side: SideId): string => {
    const count = job.counts[side]
    return count ? countWords(language, count) : valueOf(language, main.kind, job.values[side])
  }
  return (
    <li id={`text-${job.id}`} data-open={(isOpen && text !== undefined) || undefined}>
      <Go
        className="sk-row"
        page={page}
        job={job.id}
        next={toggled(opened, job.id)}
        aria-expanded={isOpen}
        data-turned={isOpen || undefined}
      >
        <svg viewBox="0 0 16 16" aria-hidden="true" focusable="false">
          <path d="m6 3.5 4.5 4.5L6 12.5" />
        </svg>
        <span className="sk-name">
          <b>{jobName(skill, job.id)[language]}</b>
          {missed ? (
            <Words is="bad">{job.failures.map((failure) => shortOf(language, failure)).join(' ')}</Words>
          ) : (
            job.asked && <q lang="en">{job.asked.short}</q>
          )}
        </span>
        <span className="sk-cells">
          {SIDES.map((side) => {
            const shown = shownOf(side)
            const tone = shown === shownOf('alone') ? undefined : toneIn(job, side, main.better)
            return (
              <Cell key={side} name={SIDE_NAMES[side][language]} tone={tone}>
                {shown}
              </Cell>
            )
          })}
          <Cell name={t('Price', 'Preço')}>
            {job.price === undefined ? '' : changeWords(language, 'price', job.price)}
          </Cell>
          <Cell name={t('Time', 'Tempo')}>
            {job.time === undefined ? '' : changeWords(language, 'time', job.time)}
          </Cell>
        </span>
      </Go>
      <div className="sk-body" inert={!isOpen}>
        <div>{text && <Whole text={text} opened={opened} page={page} />}</div>
      </div>
    </li>
  )
}

/** What the reader asked to see: the address, or the one that is on its way after a click. */
function useOpened(page: string, example?: string): Opened {
  const [params] = useSearchParams()
  const { pathname } = useLocation()
  const { location: next } = useNavigation()
  return openedIn(
    next && [pathname, page].includes(next.pathname) ? new URLSearchParams(next.search) : params,
    example,
  )
}

/** The texts that were loaded so far, so that a closing one stays readable until it is shut. */
function useLoaded(texts: Text[]): Text[] {
  const [loaded, setLoaded] = useState(texts)
  if (texts.every((text) => loaded.includes(text))) return loaded
  const next = [...texts, ...loaded.filter(({ job }) => !texts.some((text) => text.job === job))]
  setLoaded(next)
  return next
}

/** Every job of the test with what each side made of it; each one opens to the text before and after. */
export function TextList({
  skill,
  result,
  main,
  texts,
  page,
}: {
  skill: string
  /** The address of the skill itself, which the links name even when the reader came by a shorter one. */
  page: string
  result: Result
  main: Measure
  texts: Text[]
}) {
  const { t, language } = useLanguage()
  const opened = useOpened(page, result.example)
  const loaded = useLoaded(texts)
  const { jobs } = result
  const noun = (TESTED[skill]?.jobs ?? JOBS).many[language]
  const ways = result.sessions / SIDES.length / jobs.length
  return (
    <section className="sk-texts p-card k-card">
      <header>
        <h3>
          <span className="k-titled">
            {t(
              `All ${int(language, jobs.length)} ${noun}, before and after`,
              `Todos os ${int(language, jobs.length)} ${noun}, antes e depois`,
            )}
          </span>
          {ways > 1 && (
            <small>
              {t(
                `each asked in ${int(language, ways)} ways`,
                `cada um pedido de ${int(language, ways)} jeitos`,
              )}
            </small>
          )}
        </h3>
      </header>
      <p className="sk-heads" aria-hidden="true">
        <span />
        <span className="sk-cells">
          <b>{(MEASURES[main.metric]?.name ?? { en: main.metric, 'pt-br': main.metric })[language]}</b>
          <b>{t('Skill against Claude', 'Skill contra o Claude')}</b>
          {SIDES.map((side) => (
            <span key={side}>{SIDE_NAMES[side][language]}</span>
          ))}
          <span>{t('Price', 'Preço')}</span>
          <span>{t('Time', 'Tempo')}</span>
        </span>
      </p>
      <ul>
        {jobs.map((job) => (
          <Item
            key={job.id}
            skill={skill}
            job={job}
            main={main}
            text={loaded.find((text) => text.job === job.id)}
            opened={opened}
            page={page}
          />
        ))}
      </ul>
    </section>
  )
}
