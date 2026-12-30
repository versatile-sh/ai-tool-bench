import type { MouseEvent, ReactNode } from 'react'
import { isStrict } from '../../../src/data/tone.ts'
import { Badge } from '../../kit/marks.tsx'
import { CommandLine } from '../../figures/code.tsx'
import { State } from '../../figures/state.tsx'
import { displayTool } from '../bench.tsx'
import { chipsOf, type Chip } from '../score/chips.ts'
import { Five } from '../five/five.tsx'
import { BothCounts } from '../flavors/both-counts.tsx'
import type { Score } from '../score/data.server.ts'
import { headlineFor, type Headline } from '../score/headline.ts'
import { OwnRule } from '../score/own-rule.tsx'
import { PromiseList } from '../score/promises.tsx'
import { ProofList } from '../score/proofs.tsx'
import { Tested } from '../score/tested.tsx'
import { useLanguage } from '../use-language.ts'
import { changeOf } from './beside.tsx'
import type { OpenedTest, TestRow } from './data.server.ts'
import { More } from './more.tsx'
import { shortName } from './short-names.ts'

/** How many jobs have fewer right answers with the tool. */
const worseIn = (score: Score | undefined): number =>
  score?.card.model
    ? score.proofs.filter(({ right }) => right && right[1].passed < right[0].passed).length
    : 0

/** Opens the panel that holds the line of a chip, and then brings the line into view. */
function reveal(event: MouseEvent<HTMLAnchorElement>) {
  const line = document.getElementById(event.currentTarget.hash.slice(1))
  const panel = line?.closest('details.k-fold')
  if (!line || !(panel instanceof HTMLDetailsElement)) return
  event.preventDefault()
  panel.open = true
  const calm = window.matchMedia('(prefers-reduced-motion: reduce)').matches
  requestAnimationFrame(() => {
    void Promise.allSettled(panel.getAnimations({ subtree: true }).map(({ finished }) => finished)).then(
      () => {
        line.scrollIntoView({ block: 'center', behavior: calm ? 'auto' : 'smooth' })
        line.focus({ preventScroll: true })
      },
    )
  })
}

/** The largest words of the tab, with one number or word in the colour of the test. */
function Big({ said: { before, mark, after, tone } }: { said: Headline }) {
  return (
    <strong className="s-big">
      {before}
      <mark className="k-words" data-tone={tone}>
        {mark}
      </mark>
      {after}
    </strong>
  )
}

function Chips({ chips }: { chips: Chip[] }) {
  if (chips.length === 0) return null
  return (
    <ul className="s-chips">
      {chips.map(({ id, tone, text }) => (
        <li key={id}>
          <a href={`#more-${id}`} onClick={reveal}>
            <State is={tone}>{text}</State>
          </a>
        </li>
      ))}
    </ul>
  )
}

/** One opened test: what comes out in a few large words, its pictures, and everything else on demand. */
export function TestPanel({
  test,
  row,
  size,
  money,
}: {
  test: OpenedTest
  row?: TestRow
  /** For how large a job the number holds, in the size of the number. */
  size?: ReactNode
  money?: ReactNode
}) {
  const { t, language } = useLanguage()
  const { meta, main, brief, score } = test
  const said = headlineFor(language, {
    answer: score?.answer,
    word: score?.findings?.word,
    unused: Boolean(score?.unused ?? test.use?.unused),
    timed: row && !score?.answer ? changeOf(row, language) : undefined,
  })
  const chips = chipsOf(language, {
    answer: score?.answer,
    jobsWorse: worseIn(score),
    seen: test.use?.seen,
    first: score?.first,
    kept: score?.task?.kept[language],
  })
  return (
    <div className={size ? 's-test s-short whole-test' : 's-test s-short'}>
      <h2 className="s-title">
        <span className="s-kicker">
          {row?.command ? (
            <CommandLine of={row.command} prompt={false} />
          ) : (
            shortName({ id: meta.id, name: brief.name })[language]
          )}
          {meta.status.provisional && !score?.first && <Badge>{t('Provisional', 'Provisório')}</Badge>}
        </span>
        <Big said={said} />
      </h2>
      {size && <p className="whole-big">{size}</p>}
      {score && (
        <p className="s-amount">
          <Tested score={score} />
        </p>
      )}
      <Chips chips={chips} />
      {isStrict(score?.answer) && (
        <p className="s-amount">
          <OwnRule />
        </p>
      )}
      <BothCounts test={meta.id} />
      {money}
      {score?.promises && (
        <PromiseList
          promises={score.promises}
          name={displayTool(main.label[language])}
          kept={score.task?.kept[language] ?? ''}
        />
      )}
      {test.five && <Five of={test.five} name={displayTool(main.label[language])} />}
      {score && score.proofs.length > 0 && (
        <ProofList score={score} name={displayTool(main.label[language])} />
      )}
      <More test={test} />
    </div>
  )
}
