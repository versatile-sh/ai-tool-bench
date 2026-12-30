import type { ReactNode } from 'react'
import { Link, useLocation, useNavigation, useSearchParams, type LinkProps } from 'react-router'
import { MEASURES } from '../../../src/data/measures.ts'
import { int } from '../../../src/format.ts'
import { easeHeight } from '../../figures/motion.tsx'
import { State, Words } from '../../figures/state.tsx'
import { BeforeAfter } from '../before-after.tsx'
import { useLanguage } from '../use-language.ts'
import { SIDES, outcomeOf, type Amount, type Job, type Measure, type Result, type SideId } from './result.ts'
import {
  badgeOf,
  changeWords,
  countWords,
  jobName,
  lostOf,
  shortOf,
  JOBS,
  NAMES,
  SIDE_NAMES,
  TESTED,
  valueOf,
  WRITTEN,
} from './result-words.ts'
import type { Text } from './texts.server.ts'
import { openedIn, searchOf, type Opened } from './address.ts'

/** The address of one text, for a link from another place of the page. */
export const opening = (page: string, job: string) => ({
  pathname: page,
  search: searchOf({ job, side: 'skill' }),
  hash: '#texts',
})

/** A link that changes what is shown and leaves the page where it is. */
function Go({ page, next, ...rest }: Omit<LinkProps, 'to'> & { page: string; next: Opened }) {
  return (
    <Link
      {...rest}
      to={{ pathname: page, search: searchOf(next) }}
      preventScrollReset
      replace
      prefetch="intent"
    />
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

/** What a review found, how many of its reports are right, and whether it blamed code that is right. */
function Reviewed({ found, right, trapped }: { found: Amount; right?: Amount; trapped?: Amount }) {
  const { t, language } = useLanguage()
  return (
    <>
      <State is={found.right < found.of ? 'even' : 'good'}>
        {t(
          `${countWords(language, found)} planted defects found`,
          `${countWords(language, found)} defeitos plantados achados`,
        )}
      </State>
      {right && right.of > 0 && (
        <State is={right.right < right.of ? 'bad' : 'good'}>
          {t(`${countWords(language, right)} reports right`, `${countWords(language, right)} avisos certos`)}
        </State>
      )}
      {trapped && trapped.right > 0 && (
        <State is="bad">
          {t(
            `${countWords(language, trapped)} right places called wrong`,
            `${countWords(language, trapped)} lugares certos chamados de errados`,
          )}
        </State>
      )}
    </>
  )
}

/** What the judge found in the text that is open: the facts that stayed or went, and the words that are left. */
function Judged({ skill, text }: { skill: string; text: Text }) {
  const { t, language } = useLanguage()
  const { counts, notes, facts, failed, beside, alone } = text
  const counted = text.program && !('found' in text) ? Object.entries(TESTED[skill]?.counted ?? {}) : []
  const { proofs, found, right, trapped } = counts
  const [kept, removed, earned] = [counts['kept'], counts['removed'], counts['left']]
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
      {found && <Reviewed found={found} right={right} trapped={trapped} />}
      {counted.flatMap(([name, words]) => {
        const [own, without] = [counts[name], alone?.[name]]
        return own
          ? [
              <State key={name} is={own.right === own.of ? 'good' : 'bad'}>
                {countWords(language, own)} {words[language]}
                {without &&
                  without.right !== own.right &&
                  t(
                    ` (Claude alone: ${int(language, without.right)})`,
                    ` (só o Claude: ${int(language, without.right)})`,
                  )}
              </State>,
            ]
          : []
      })}
      {!kept && !found && counted.length === 0 && (
        <State is={failed.length > 0 ? 'bad' : 'good'}>
          {failed.length > 0
            ? failed.map((check) => `${lostOf(check).short[language]}.`).join(' ')
            : beside?.right
              ? t('Both right', 'Os dois acertaram')
              : t('Everything right', 'Tudo certo')}
        </State>
      )}
      {proofs && (
        <State is={proofs.right < proofs.of ? 'bad' : 'good'}>
          {t(
            `${countWords(language, proofs)} breaks proven with a script`,
            `${countWords(language, proofs)} quebras provadas com um script`,
          )}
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
      {earned && left !== undefined && earned.right !== left && notes.lost.length > 0 && (
        <p>
          {t(
            `It counts as ${countWords(language, earned)}: words taken out of a file that lost a fact earn nothing.`,
            `Conta como ${countWords(language, earned)}: num arquivo que perdeu um fato, tirar palavras não vale nada.`,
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

/** One text in full: who wrote it, what was asked, what the judge found, and both versions side by side. */
function Whole({ skill, text, opened, page }: { skill: string; text: Text; opened: Opened; page: string }) {
  const { t, language } = useLanguage()
  const { job, side, way, ways, asked, pages, notes, counts, beside } = text
  const chosen = opened.job === job ? (opened.way ?? way) : way
  const from = beside && opened.side === 'alone' ? side : opened.side
  const scored = (one: SideId, count?: Amount): string =>
    SIDE_NAMES[one][language] +
    (count
      ? counts['found']
        ? t(`: ${countWords(language, count)} found`, `: ${countWords(language, count)} achados`)
        : t(`: ${countWords(language, count)} right`, `: ${countWords(language, count)} certos`)
      : '')
  return (
    <div className="sk-text">
      <div className="sk-turns">
        <Turn label={beside ? t('Beside Claude alone', 'Ao lado do Claude') : t('Written by', 'Escrito por')}>
          {SIDES.filter((one) => !beside || one !== 'alone').map((one) => (
            <Go
              key={one}
              page={page}
              next={{ ...opened, side: one }}
              aria-current={one === from ? 'true' : undefined}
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
                next={{ ...opened, way: id }}
                aria-current={id === chosen ? 'true' : undefined}
                data-tone={wrong ? 'bad' : undefined}
                aria-label={wrong ? t(`${id}, went wrong`, `${id}, deu errado`) : undefined}
              >
                {id}
              </Go>
            ))}
          </Turn>
        )}
      </div>
      <div className="sk-arrives" key={`${job}-${side}-${way}`}>
        {asked && (
          <blockquote className="sk-asked" lang="en">
            {asked}
          </blockquote>
        )}
        <Judged skill={skill} text={text} />
        <BeforeAfter
          pages={pages}
          before={beside && scored('alone', beside.counts['found'] ?? beside.counts['verdicts'])}
          after={beside ? scored(side, counts['found'] ?? counts['verdicts']) : WRITTEN[side][language]}
          counted={text.program ? undefined : t('overused words', 'palavras batidas')}
          lost={new Set(notes.lost.map(({ file }) => file))}
        />
      </div>
    </div>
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

/** One text of the test, before and after, and the list of all of them, which changes the text in its place. */
export function Texts({
  skill,
  result,
  main,
  text,
  page,
}: {
  skill: string
  /** The address of the skill itself, which the links name even when the reader came by a shorter one. */
  page: string
  result: Result
  main: Measure
  text: Text
}) {
  const { t, language } = useLanguage()
  const found = useOpened(page, result.example)
  const { jobs } = result
  const opened = jobs.some(({ id }) => id === found.job) ? found : { ...found, job: text.job }
  const noun = (TESTED[skill]?.jobs ?? JOBS).many
  const ways = result.sessions / SIDES.length / jobs.length
  return (
    <section className="sk-texts" id="texts">
      <header>
        <h3>
          {`${int(language, jobs.length)} ${noun[language]}, `}
          {text.beside ? t('side by side', 'lado a lado') : t('before and after', 'antes e depois')}
        </h3>
        <p>
          {ways > 1
            ? t(
                `The skill against Claude alone, on average of ${int(language, ways)} ways to ask`,
                `A skill contra só o Claude, na média de ${int(language, ways)} jeitos de pedir`,
              )
            : t('The skill against Claude alone', 'A skill contra só o Claude')}
        </p>
      </header>
      <nav
        className="sk-choose"
        aria-label={
          text.beside ? t('Choose a job', 'Escolha uma tarefa') : t('Choose a text', 'Escolha um texto')
        }
      >
        <ul>
          {jobs.map((job) => {
            const { tone, words } = badgeOf(job, main.better)
            return (
              <li key={job.id}>
                <Go
                  page={page}
                  next={{ job: job.id, side: opened.side }}
                  aria-current={job.id === opened.job ? 'true' : undefined}
                >
                  <span>
                    {jobName(skill, job.id)[language]}
                    <span className="p-hidden">:</span>
                  </span>{' '}
                  <State is={tone}>{words[language]}</State>
                </Go>
              </li>
            )
          })}
        </ul>
      </nav>
      <div className="sk-shown" ref={easeHeight}>
        <Whole skill={skill} text={text} opened={opened} page={page} />
      </div>
    </section>
  )
}

function Cell({ name, tone, children }: { name: string; tone?: string; children: ReactNode }) {
  return (
    <span>
      <i>{name} </i>
      <b data-tone={tone}>{children}</b>
    </span>
  )
}

/** The numbers of every text: what each side left in it, and what the skill cost and took. */
export function TextNumbers({
  skill,
  jobs,
  main,
  clock,
}: {
  skill: string
  jobs: Job[]
  main: Measure
  /** The measure of the time, whose name stands over the last column. */
  clock?: string
}) {
  const { t, language } = useLanguage()
  const shownOf = (job: Job, side: SideId): string => {
    const count = job.counts[side]
    return count ? countWords(language, count) : valueOf(language, main.kind, job.values[side])
  }
  const change = (kind: 'price' | 'time', value?: number) =>
    value === undefined ? t('not measured', 'não medido') : changeWords(language, kind, value)
  return (
    <div className="sk-numbers">
      <p className="sk-heads" aria-hidden="true">
        <span />
        <span className="sk-cells">
          <b>{(MEASURES[main.metric]?.name ?? { en: main.metric, 'pt-br': main.metric })[language]}</b>
          <b>{t('Skill against Claude', 'Skill contra o Claude')}</b>
          {SIDES.map((side) => (
            <span key={side}>{SIDE_NAMES[side][language]}</span>
          ))}
          <span>{t('Price', 'Preço')}</span>
          <span>
            {
              (NAMES[clock ?? ''] ?? MEASURES[clock ?? '']?.name ?? { en: 'Time', 'pt-br': 'Tempo' })[
                language
              ]
            }
          </span>
        </span>
      </p>
      <ul>
        {jobs.map((job) => (
          <li key={job.id} className="sk-row">
            <span className="sk-name">
              <b>{jobName(skill, job.id)[language]}</b>
              {job.failures.length > 0 ? (
                <Words is="bad">{job.failures.map((failure) => shortOf(language, failure)).join(' ')}</Words>
              ) : (
                job.asked && <q lang="en">{job.asked.short}</q>
              )}
            </span>
            <span className="sk-cells">
              {SIDES.map((side) => {
                const shown = shownOf(job, side)
                const { is, slight } = outcomeOf(job, main.better, side)
                const tone = is === 'same' ? undefined : slight ? 'even' : is === 'better' ? 'good' : 'bad'
                return (
                  <Cell key={side} name={SIDE_NAMES[side][language]} tone={tone}>
                    {shown}
                  </Cell>
                )
              })}
              <Cell name={t('Price', 'Preço')}>{change('price', job.price)}</Cell>
              <Cell name={t('Time', 'Tempo')}>{change('time', job.time)}</Cell>
            </span>
          </li>
        ))}
      </ul>
    </div>
  )
}
