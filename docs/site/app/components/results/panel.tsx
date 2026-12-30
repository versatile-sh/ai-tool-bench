import { RouteLink } from '../../kit/router/route-link.tsx'
import { Link } from 'react-router'
import { firstPartWords, recordedWords } from '../../../src/data/first-part.ts'
import { int } from '../../../src/format.ts'
import { Button } from '../../kit/button.tsx'
import { Cell, Cells } from '../../figures/panel.tsx'
import { Duel, type Better } from '../../figures/duel.tsx'
import { Fold } from '../../figures/fold.tsx'
import { State } from '../../figures/state.tsx'
import { displayTool, ToolIcon } from '../bench.tsx'
import { METRICS, type MeasureId as MeasureName } from '../../../src/data/scorecard.ts'
import type { Brief } from '../score/data.server.ts'
import { Finding } from '../score/answer.tsx'
import { Picture } from '../score/picture.tsx'
import { isOpen, NAMES, shortOf } from '../score/words.ts'
import { Stated } from '../score/stated.tsx'
import { Tested } from '../score/tested.tsx'
import { OursMark } from '../ours-mark.tsx'
import { SwitchOnCard } from '../switch-on/switch-on.tsx'
import { useLanguage } from '../use-language.ts'
import { LABELS, WAITED, type MeasureId } from './kinds.ts'
import type { Entry, Waiting } from './list.server.ts'
import {
  asideOf,
  chanceOf,
  leadOf,
  noResult,
  pairOf,
  setupOf,
  useOf,
  withoutName,
  type Pair,
  type Speech,
} from './words.ts'

const betterOf = ({ marks }: Pair, unused: boolean): Better =>
  unused ? 'same' : marks[0] === 'better' ? 'without' : marks[0] === 'worse' ? 'with' : 'same'

type DuelOf = { entry: Entry; measure: MeasureId; pair?: Pair }

function ToolDuel({ entry, measure, pair }: DuelOf) {
  const speech = useLanguage()
  const { t, language, path } = speech
  const { other, metric } = entry.readings[measure] ?? {}
  const name = (metric === METRICS.modelTime ? WAITED : LABELS[measure])[language]
  const label = other ? (
    <>
      {name}
      <Link
        to={path(other.href)}
        title={other.name[language]}
        aria-label={`${t('from another test', 'de outro teste')}: ${other.name[language]}`}
      >
        {t('another test', 'outro teste')}
      </Link>
    </>
  ) : (
    name
  )
  return (
    <Duel
      label={label}
      names={[withoutName(entry, speech), t('With', 'Com')]}
      values={pair?.texts}
      better={pair && betterOf(pair, entry.unused)}
      difference={pair?.note}
      chance={pair?.chance || pair?.small}
      share={pair?.share}
      best={t('Better', 'Melhor')}
      missing={t('not measured', 'não medido')}
    />
  )
}

const pairsOf = ({ readings, measures }: Entry, { language }: Speech) =>
  Object.fromEntries(
    measures.flatMap((measure) => {
      const reading = readings[measure]
      return reading ? [[measure, pairOf(language, reading)]] : []
    }),
  )

type EntryOf = { entry: Entry }

/** What the main test of a tool measured, always in the same order. */
export function Measures({ entry }: EntryOf) {
  const pairs = pairsOf(entry, useLanguage())
  const { measures } = entry
  return (
    <Cells columns={2}>
      {measures.map((measure) => (
        <ToolDuel key={measure} entry={entry} measure={measure} pair={pairs[measure]} />
      ))}
    </Cells>
  )
}

/** The verdict in a few words, the rest of it on demand, and the test behind the numbers. */
export function Verdict({ entry }: EntryOf) {
  const speech = useLanguage()
  const { t, language, path } = speech
  const { main, unused, measures, text, awaited } = entry
  const chance = unused ? undefined : chanceOf(pairsOf(entry, speech), measures, speech)
  const more = [useOf(entry, speech), ...asideOf(entry, speech), chance].filter(Boolean).join(' ')
  return (
    <>
      <strong>{leadOf(entry, speech)}</strong>
      {more && (
        <Fold title={t('Why?', 'Por quê?')}>
          <p>{more}</p>
        </Fold>
      )}
      <p>
        <Link to={path(main.href)}>{main.name[language]}</Link> · {setupOf(main, text, speech)}
      </p>
      {awaited && (
        <div className="list-awaited">
          <strong>
            {t('Whole jobs', 'Tarefas inteiras')}: {noResult(speech).toLowerCase()}.
          </strong>
        </div>
      )}
    </>
  )
}

/** The name of a tool and what it does. */
function Head({ tool, what, own }: { tool: string; what: string; own?: boolean }) {
  const { path } = useLanguage()
  return (
    <header>
      <h2>
        <RouteLink to={path(`/ai/${tool}`)} viewTransition>
          <ToolIcon tool={tool} />
          {displayTool(tool)}
        </RouteLink>
        {own && <OursMark />}
      </h2>
      <p>{what}</p>
    </header>
  )
}

/** The way to the tests of a tool, at the right end of its card. */
function SeeTests({ tool, tests }: { tool: string; tests: number }) {
  const { t, language, path } = useLanguage()
  return (
    <div className="list-tests">
      <Button href={path(`/ai/${tool}/tests`)} main icon="list-checks">
        {tests === 1
          ? t('See the test', 'Ver o teste')
          : t(`See ${int(language, tests)} tests`, `Ver ${int(language, tests)} testes`)}
      </Button>
    </div>
  )
}

/** A tool without any result of ours: what it does and that we know nothing yet. */
export function WaitingPanel({ entry: { tool, what } }: { entry: Waiting }) {
  const speech = useLanguage()
  return (
    <article className="list-tool k-card" id={tool}>
      <Head tool={tool} what={what[speech.language]} />
      <p>
        <State is="none">{noResult(speech)}</State>
      </p>
    </article>
  )
}

/** The facts are named by what the test looked for, so that the word needs no explanation. */
const labelOf = (id: MeasureName, task: Brief['task'], { language, t }: ReturnType<typeof useLanguage>) =>
  id === 'factsRead' && task
    ? t(`Kept: ${task.kept.en}`, `Mantidos: ${task.kept['pt-br']}`)
    : NAMES[id][language]

/** Whether the tool pays, in one line, with the test behind it and what nobody measured yet. */
function Answer({ entry: { main }, score }: { entry: Entry; score: Brief }) {
  const words = useLanguage()
  const { t, language, path } = words
  const { card, answer, task, items, first } = score
  const said = answer && task && shortOf(language, answer, task.kept[language])
  return (
    <div className="list-answer">
      {answer && said ? (
        <>
          <strong>
            <Stated answer={answer} />
          </strong>
          <p>
            <Finding answer={answer} said={said} />
          </p>
          {answer.because && <p>{answer.because[language]}</p>}
          <small>
            <Tested score={score} />
          </small>
          {first && <small>{(isOpen(answer) ? recordedWords : firstPartWords)(language, first)}</small>}
        </>
      ) : (
        <p>
          <State is="none">{noResult(words)}</State>
        </p>
      )}
      <small>
        <Link to={path(main.href)}>
          {task ? task.asked[language].replace('{n}', int(language, items)) : main.name[language]}
        </Link>
      </small>
      {!card.model && (
        <small>
          {t('Speed and reasoning: not tested yet', 'Velocidade e raciocínio: ainda não testados')}
        </small>
      )}
    </div>
  )
}

/** The two measures that decide, without and with the tool. */
function Scores({ score, name }: { score: Brief; name: string }) {
  const words = useLanguage()
  const { card, answer, task } = score
  const rows: MeasureName[] = card.model ? ['price', 'right'] : ['read', 'factsRead']
  return (
    <div className="list-scores">
      {rows.map((id) => (
        <Cell key={id} label={labelOf(id, task, words)}>
          <Picture
            card={card}
            main={id}
            name={name}
            note={id === 'right' ? answer?.leftOut?.[words.language] : undefined}
          />
        </Cell>
      ))}
    </div>
  )
}

/** One tool in the list: what it does, whether it pays and the two measures that say so. */
export function ToolPanel({ entry, score }: EntryOf & { score?: Brief }) {
  const { language } = useLanguage()
  const { tool, tests, what, own, switchOn } = entry
  return (
    <article className="list-tool k-card" id={tool}>
      <Head tool={tool} what={what[language]} own={own} />
      {score ? (
        <Answer entry={entry} score={score} />
      ) : (
        <div className="list-answer">
          <Verdict entry={entry} />
        </div>
      )}
      {score ? <Scores score={score} name={displayTool(tool)} /> : <Measures entry={entry} />}
      {switchOn && <SwitchOnCard of={switchOn} />}
      <SeeTests tool={tool} tests={tests} />
    </article>
  )
}
