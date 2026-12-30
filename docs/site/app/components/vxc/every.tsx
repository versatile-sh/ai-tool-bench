import { amounts } from '../../../src/data/duel.ts'
import { int } from '../../../src/format.ts'
import { Fold } from '../../figures/fold.tsx'
import { useLanguage } from '../use-language.ts'
import { timesOf } from './bars.tsx'
import type { Race } from './data.server.ts'
import { OURS, RIVAL } from './words.ts'

function Values({ metric, values, lost }: { metric: string; values: [number, number]; lost: string }) {
  const { language } = useLanguage()
  const [before, after] = amounts(language, metric, values)
  const slower = values[1] > values[0]
  return (
    <>
      <td className="vxc-amount">{before}</td>
      <td className="vxc-amount">{after}</td>
      <td data-side={slower ? 'lose' : 'win'}>
        {timesOf(language, values)}
        {slower && <small> {lost}</small>}
      </td>
    </>
  )
}

/** The name of a repository, with the way to its page. */
export function Repository({ id }: { id: string }) {
  const [owner, name] = id.split('/')
  return (
    <a href={`https://github.com/${id}`}>
      {owner}/<wbr />
      {name}
    </a>
  )
}

/** Every repository of a task with the numbers of both linters, closed until somebody asks for it. */
export function Every({ race }: { race: Race }) {
  const { t, language } = useLanguage()
  const { rows, time, memory } = race
  const count = int(language, rows.length)
  const other = int(language, rows.filter(({ same }) => !same).length)
  return (
    <Fold
      title={t(
        `All ${count} repositories, ${other} with other findings`,
        `Os ${count} repositórios, ${other} com outros avisos`,
      )}
    >
      <table className="vxc-table">
        <thead>
          <tr>
            <th scope="col">{t('Repository', 'Repositório')}</th>
            <th scope="col" className="vxc-amount">
              {t('Time', 'Tempo')} {RIVAL}
            </th>
            <th scope="col" className="vxc-amount">
              {t('Time', 'Tempo')} {OURS}
            </th>
            <th scope="col">{t('Faster', 'Mais rápido')}</th>
            <th scope="col" className="vxc-amount">
              {t('Memory', 'Memória')} {RIVAL}
            </th>
            <th scope="col" className="vxc-amount">
              {t('Memory', 'Memória')} {OURS}
            </th>
            <th scope="col">{t('Less memory', 'Menos memória')}</th>
            <th scope="col">{t('Findings', 'Avisos')}</th>
          </tr>
        </thead>
        <tbody>
          {rows.map((row) => (
            <tr key={row.id}>
              <th scope="row">
                <Repository id={row.id} />
              </th>
              <Values metric={time.metric} values={row.time} lost={t('slower', 'mais lento')} />
              <Values metric={memory.metric} values={row.memory} lost={t('more', 'mais')} />
              <td data-side={row.same ? undefined : 'lose'}>
                {row.same ? t('same', 'iguais') : t('different', 'diferentes')}
              </td>
            </tr>
          ))}
        </tbody>
      </table>
    </Fold>
  )
}
