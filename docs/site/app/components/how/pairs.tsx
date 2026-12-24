import { int } from '../../../src/format.ts'
import { Cell, Cells } from '../../kit/index.tsx'
import { displayTool } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import type { Plan } from './how.server.ts'

/** What is fixed before recording: how many pairs each tool gets, and that the requests read like real ones. */
export function Fixed({ plan: { pairs, model } }: { plan: Plan }) {
  const { t, language, tag } = useLanguage()
  const larger = new Intl.ListFormat(tag, { type: 'conjunction' }).format(pairs.larger.tools.map(displayTool))
  const counts: [string, string][] = [
    [
      `${int(language, pairs.first.from)} ${t('to', 'a')} ${int(language, pairs.first.to)}`,
      t('pairs per tool in a first part', 'pares por ferramenta na primeira parte'),
    ],
    [int(language, pairs.larger.pairs), t(`pairs in the end for ${larger}`, `pares no fim para ${larger}`)],
    [
      `${int(language, pairs.rest)} ${t('or more', 'ou mais')}`,
      t('pairs in the end for every other tool', 'pares no fim para as outras'),
    ],
    ...(model ? [[model, t('does the work', 'faz o trabalho')] satisfies [string, string]] : []),
  ]
  return (
    <div className="how-counts">
      <Cells columns={counts.length === 4 ? 4 : 3}>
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
