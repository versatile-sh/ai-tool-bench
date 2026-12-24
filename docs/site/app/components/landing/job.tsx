import { Link } from 'react-router'
import type { MeasureId } from '../../../src/data/scorecard.ts'
import { Dot, Measure } from '../../kit/figures.tsx'
import { ToolMark, toolName } from '../../kit/tools.tsx'
import { NAMES, UNITS, valueOf } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Tool } from './data.server.ts'
import type { Picking } from './use-pick.ts'
import { hasVerdict, judged } from './words.ts'

const FIRST: MeasureId[] = ['price', 'right', 'total', 'reasoned']

const MORE: MeasureId[] = ['wait', 'read', 'written', 'toolCalls', 'requests', 'thinkingCalls']

function Rows({ ids, tool }: { ids: MeasureId[]; tool: Tool }) {
  const { language, t } = useLanguage()
  const rows = ids.flatMap((id) => tool.rows.find((row) => row.id === id) ?? [])
  return rows.map((row) => {
    const [without, own] = row.sides
    return (
      <Measure
        key={row.id}
        name={NAMES[row.id][language]}
        note={UNITS[row.id]?.[language]}
        without={{ name: t('without', 'sem'), text: valueOf(language, row.id, without), size: without.value }}
        own={{ name: t('with it', 'com ela'), text: valueOf(language, row.id, own), size: own.value }}
        {...judged(language, row)}
      />
    )
  })
}

/** Scrolls a row of controls sideways until the pressed one shows, without moving the page. */
function reveal(pressed: HTMLElement | null) {
  const row = pressed?.parentElement
  if (!pressed || !row) return
  const [left, right] = [
    pressed.offsetLeft - row.offsetLeft,
    pressed.offsetLeft - row.offsetLeft + pressed.offsetWidth,
  ]
  if (left < row.scrollLeft || right > row.scrollLeft + row.clientWidth)
    row.scrollLeft = left - row.clientWidth / 3
}

/** The same job without and with one tool, measure by measure. */
export function Job({ tools, pick }: { tools: Tool[]; pick: Picking }) {
  const { language, t, path } = useLanguage()
  const byChange = tools.toSorted((a, b) => a.answer.change - b.answer.change)
  const first = byChange.find(({ tone }) => hasVerdict(tone)) ?? byChange[0]
  const shown = tools.find(({ tool }) => tool === pick.picked) ?? first
  if (!shown) return null
  return (
    <section className="lp-part lp-job k-card" aria-labelledby="lp-job">
      <h2 id="lp-job" className="k-titled">
        {t('The same job, twice', 'A mesma tarefa, duas vezes')}
      </h2>
      <p>
        {t(
          'Once without the tool, once with it. Each number is the average of one job.',
          'Uma vez sem a ferramenta, outra com ela. Cada número é a média de uma tarefa.',
        )}
      </p>
      <div className="lp-picker" role="group" aria-label={t('Tool to show', 'Ferramenta mostrada')}>
        {tools.map(({ tool, tone }) => (
          <button
            key={tool}
            ref={shown.tool === tool ? reveal : undefined}
            type="button"
            aria-pressed={shown.tool === tool}
            onClick={() => pick.pick(tool)}
          >
            <ToolMark tool={tool} />
            {toolName(tool)}
            <Dot tone={tone} />
          </button>
        ))}
      </div>
      <p className="lp-what">{shown.what[language]}</p>
      <Rows ids={FIRST} tool={shown} />
      <details className="lp-more">
        <summary>{t('Waiting, text, tools and more', 'Espera, texto, ferramentas e mais')}</summary>
        <Rows ids={MORE} tool={shown} />
      </details>
      <p className="lp-after">
        <Link to={path(`${shown.href}/numbers`)}>
          {t(`Every number of ${toolName(shown.tool)}`, `Todos os números de ${toolName(shown.tool)}`)}
        </Link>
      </p>
    </section>
  )
}
