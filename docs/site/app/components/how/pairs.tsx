import { int } from '../../../src/format.ts'
import { Cell, Cells } from '../../figures/panel.tsx'
import { useLanguage } from '../use-language.ts'
import type { Plan } from './how.server.ts'

/** How large the tests with Claude are, and that the requests read like real ones. */
export function Fixed({ plan: { pairs, model } }: { plan: Plan }) {
  const { t, language } = useLanguage()
  const [fewest, most] = (pairs ?? []).map((count) => int(language, count))
  const range = fewest === most ? fewest : `${fewest} ${t('to', 'a')} ${most}`
  const counts: [string, string][] = [
    ...(range ? [[range, t('pairs per tool', 'pares por ferramenta')] satisfies [string, string]] : []),
    ...(model ? [[model, t('does the work', 'faz o trabalho')] satisfies [string, string]] : []),
  ]
  return (
    <div className="how-counts">
      <Cells columns={2}>
        {counts.map(([value, name]) => (
          <Cell key={name}>
            <p>
              <b>{value}</b> {name}
            </p>
          </Cell>
        ))}
      </Cells>
      <p className="how-fixed">
        {t(
          'A pair is one job without and with the tool. Sizes are fixed before recording; requests read like real ones.',
          'Um par é uma tarefa sem e com a ferramenta. Os tamanhos são fixados antes de gravar; os pedidos soam como os de gente.',
        )}
      </p>
    </div>
  )
}
