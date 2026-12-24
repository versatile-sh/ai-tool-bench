import { useRef, useState, type ReactNode } from 'react'
import { Link } from 'react-router'
import { duel, isSlight } from '../../../src/data/duel.ts'
import { isSmallLoss } from '../../../src/data/loss.ts'
import type { Side } from '../../../src/data/item.server.ts'
import { testPath } from '../../../src/data/paths.ts'
import { int, percent } from '../../../src/format.ts'
import { Button, Cells, Duel, PageHead, Panel, Segmented } from '../../kit/index.tsx'
import { Icon, displayTool } from '../bench.tsx'
import { measureName } from '../comparison.tsx'
import { TextPane } from '../text-pane.tsx'
import { useLanguage } from '../use-language.ts'
import type { ToolItem } from './data.server.ts'

type Arm = ToolItem['view']['arms'][number]

const LENGTH = 'characters'

/** Where the reader is, the name of the item and the way to its neighbours. */
export function ItemHeader({ item }: { item: ToolItem }) {
  const { t, language, path } = useLanguage()
  const { view, name, position, count } = item
  const tool = path(`/${view.suite}/${view.tool}`)
  const to = (slug: string) => `${tool}/${view.caseId}/${slug}`
  return (
    <PageHead
      back={
        <>
          <Link to={tool}>{displayTool(view.tool)}</Link>
          {' / '}
          <Link to={path(testPath(view.suite, view.tool, view.caseId))}>{name[language]}</Link>
        </>
      }
      name={<span className="t-item-name">{view.title ?? view.id}</span>}
    >
      <nav className="t-near" aria-label={t('Other items of this test', 'Outros itens deste teste')}>
        {view.previous && (
          <Button to={to(view.previous.slug)}>
            <Icon name="back" />
            {t('Previous', 'Anterior')}
          </Button>
        )}
        <span>{t(`${position} of ${count}`, `${position} de ${count}`)}</span>
        {view.next && (
          <Button to={to(view.next.slug)}>
            {t('Next', 'Próximo')}
            <Icon name="next" />
          </Button>
        )}
      </nav>
    </PageHead>
  )
}

const sharesOf = (first: number, second: number): [number, number] => {
  const top = Math.max(first, second) || 1
  return [(100 * first) / top, (100 * second) / top]
}

/** The size of the text and the details that are still in it, both sides. */
function Sizes({ view, arm }: { view: ToolItem['view']; arm: Arm }) {
  const { t, language } = useLanguage()
  const names: [string, string] = [t('Without', 'Sem'), t('With', 'Com')]
  const best = t('Better', 'Melhor')
  const missing = t('not published', 'não publicado')
  const cell = (metric: string, label: string, first?: number, second?: number) => {
    if (first === undefined || second === undefined)
      return <Duel key={metric} label={label} names={names} missing={missing} />
    const pair = duel(language, { metric, better: 'lower' }, [first, second])
    return (
      <Duel
        key={metric}
        label={label}
        names={names}
        values={pair.texts}
        better={pair.marks[0] === 'better' ? 'without' : pair.marks[1] === 'better' ? 'with' : 'same'}
        difference={first > 0 ? percent(language, 100 * (second / first - 1)) : pair.note}
        chance={pair.small}
        doubt={!isSmallLoss((arm.hiddenCount ?? 0) / (view.wanted || 1))}
        note={pair.marks[0] === 'equal' ? pair.note : undefined}
        share={sharesOf(first, second)}
        best={best}
      />
    )
  }
  const { wanted } = view
  const kept = arm.facts
  return (
    <Cells columns={2}>
      {view.metric && cell(view.metric, measureName(view.metric, language), view.baseline.value, arm.value)}
      {wanted === undefined || kept === undefined ? (
        cell(
          LENGTH,
          t('Length in characters', 'Tamanho em caracteres'),
          view.baseline.characters,
          arm.characters,
        )
      ) : (
        <Duel
          label={t('Facts of the original that are still there', 'Fatos do original que continuam lá')}
          names={names}
          values={[int(language, wanted), int(language, kept)]}
          better={kept < wanted ? 'without' : 'same'}
          chance={kept < wanted && isSlight(100 * (kept / wanted - 1))}
          difference={int(language, kept - wanted)}
          note={kept < wanted ? undefined : t('all of them', 'todos')}
          share={sharesOf(wanted, kept)}
          best={best}
        />
      )}
    </Cells>
  )
}

/** The details that are gone, and a way to walk through them in the text at the left. */
function Missing({
  arm,
  label,
  marked,
  onShow,
}: {
  arm: Arm
  label: string
  marked: boolean
  onShow: () => void
}) {
  const { t, language } = useLanguage()
  const seen = useRef(-1)
  if (!arm.hiddenCount || arm.hidden.length === 0) return null
  const rest = arm.hiddenCount - arm.hidden.length
  const showNext = () => {
    const marks = document.querySelectorAll('[data-half="before"] mark.lost')
    if (marks.length === 0) return
    seen.current = (seen.current + 1) % marks.length
    onShow()
    requestAnimationFrame(() => marks[seen.current]?.scrollIntoView({ block: 'center' }))
  }
  return (
    <div className="t-missing">
      <p>
        {arm.hiddenCount === 1
          ? t(`1 detail is gone with ${label}`, `1 detalhe some com ${label}`)
          : t(
              `${int(language, arm.hiddenCount)} facts are gone with ${label}`,
              `${int(language, arm.hiddenCount)} fatos somem com ${label}`,
            )}
      </p>
      <ul>
        {arm.hidden.map((value) => (
          <li key={value}>
            <code>{value}</code>
          </li>
        ))}
        {rest > 0 && <li>{t(`and ${int(language, rest)} more`, `e mais ${int(language, rest)}`)}</li>}
      </ul>
      {marked && (
        <button type="button" className="k-button" onClick={showNext}>
          {t('Show the next one in the text', 'Mostrar o próximo no texto')}
        </button>
      )}
    </div>
  )
}

function Half({
  title,
  side,
  raw,
  children,
}: {
  title: string
  side: Side
  raw: string
  children: ReactNode
}) {
  const { t, copy } = useLanguage()
  return (
    <>
      <header>
        <h2>{title}</h2>
        {side.characters !== undefined && !side.withheld && <a href={raw}>{t('Plain text', 'Texto puro')}</a>}
      </header>
      {side.command && (
        <pre className="t-command">
          <code>{side.command}</code>
        </pre>
      )}
      {children}
      {side.cut && <p className="t-cut">{copy.itemView.truncated}</p>}
    </>
  )
}

/** One item with both texts beside each other; other sides of the test can be picked. */
export function ItemPanel({ item }: { item: ToolItem }) {
  const { t, language, path } = useLanguage()
  const { view, labels } = item
  const [picked, setPicked] = useState(item.first)
  const [side, setSide] = useState('before')
  const arm = view.arms.find((candidate) => candidate.arm === picked) ?? view.arms[0]
  if (!arm) return null
  const base = path(`/${view.suite}/${view.tool}/${view.caseId}/${view.slug}`)
  const named = (id: string) => displayTool(labels[id]?.[language] ?? id)
  const raw = (id: string) => `${base}/raw/${encodeURIComponent(id)}`
  const [without, using] = [t('Without', 'Sem'), t('With', 'Com')]
  return (
    <Panel tool={view.tool}>
      {view.arms.length > 1 && (
        <div className="t-arms">
          <span>{t('With', 'Com')}</span>
          <Segmented
            name="arm"
            legend={t('Which side to compare', 'Qual lado comparar')}
            options={view.arms.map((candidate) => ({ value: candidate.arm, label: named(candidate.arm) }))}
            value={arm.arm}
            onChange={setPicked}
          />
        </div>
      )}
      <Sizes key={arm.arm} view={view} arm={arm} />
      <Missing
        key={`${view.slug}-${arm.arm}`}
        arm={arm}
        label={named(arm.arm)}
        marked={view.highlighted}
        onShow={() => setSide('before')}
      />
      <div className="t-which">
        <Segmented
          name="side"
          legend={t('Which text to show', 'Qual texto mostrar')}
          options={[
            { value: 'before', label: without },
            { value: 'after', label: using },
          ]}
          value={side}
          onChange={setSide}
        />
      </div>
      <div className="t-halves" data-side={side}>
        <section data-half="before">
          <Half
            title={`${without}: ${named(view.baseline.arm)}`}
            side={view.baseline}
            raw={raw(view.baseline.arm)}
          >
            <TextPane
              key={view.slug}
              text={view.baseline.text}
              preview={view.baseline.preview}
              arm={arm.arm}
              base={base}
              side={view.baseline.arm}
              characters={view.baseline.characters}
              withheld={view.baseline.withheld}
            />
          </Half>
        </section>
        <div data-half="after">
          {view.arms.map((candidate) => (
            <section key={candidate.arm} data-picked={candidate.arm === arm.arm}>
              <Half title={`${using}: ${named(candidate.arm)}`} side={candidate} raw={raw(candidate.arm)}>
                <TextPane
                  key={view.slug}
                  text={candidate.text}
                  preview={candidate.preview}
                  arm={candidate.arm}
                  base={base}
                  side={candidate.arm}
                  characters={candidate.characters}
                  withheld={candidate.withheld}
                />
              </Half>
            </section>
          ))}
        </div>
      </div>
    </Panel>
  )
}
