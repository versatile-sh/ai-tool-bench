import { Cells, Panel } from '../../figures/panel.tsx'
import { Marked } from '../../kit/marks.tsx'
import { PageHead } from '../../figures/page.tsx'
import { Tabs } from '../../figures/tabs.tsx'
import { VxcCall } from '../select/call.tsx'
import { useLanguage } from '../use-language.ts'
import { How, Versions, Why } from './about.tsx'
import { Pair } from './bars.tsx'
import type { Findings, Race, TaskId } from './data.server.ts'
import { Every } from './every.tsx'
import { EveryFinding, Same } from './findings.tsx'
import { Score } from './score.tsx'
import { OURS, RIVAL, TASK, taskPath } from './words.ts'
import '../../styles/vxc.css'

type Props = { race: Race; tasks: TaskId[]; findings?: Findings }

/** vxc against golangci-lint: first whether both report the same, then time and memory, one task at a time. */
export function Vxc({ race, tasks, findings }: Props) {
  const { t, language, path } = useLanguage()
  const { release, rows, choice } = race
  return (
    <div className="k-page p-cards vxc-page">
      <PageHead
        name={<Marked>{OURS.toUpperCase()}</Marked>}
        say={t(
          `Our linter for Go against ${RIVAL}, measured by us.`,
          `O nosso linter de Go contra o ${RIVAL}, medido por nós.`,
        )}
      />
      {findings && (
        <Same findings={findings}>
          <EveryFinding rows={findings.rows} />
          <How told={findings} />
        </Same>
      )}
      <Tabs
        label={t('Tasks', 'Tarefas')}
        items={tasks.map((id) => ({
          to: path(taskPath(id)),
          label: TASK[id][language],
          end: id === 'cold',
        }))}
      />
      <Panel foot={<Versions release={release} />}>
        <Cells columns={2}>
          <Pair
            title={t('Average time per repository', 'Tempo médio por repositório')}
            reading={race.time}
            said={{ win: t('as fast', 'mais rápido'), lose: t('slower', 'mais lento') }}
          >
            <Score
              rows={rows}
              pick={({ time }) => time}
              said={{ win: t('Faster in', 'Mais rápido em'), lose: t('slower in', 'mais lento em') }}
            />
          </Pair>
          <Pair
            title={t('Average peak memory', 'Pico médio de memória')}
            reading={race.memory}
            said={{ win: t('less', 'menos'), lose: t('more', 'mais') }}
          >
            <Score
              rows={rows}
              pick={({ memory }) => memory}
              said={{ win: t('Less in', 'Menos em'), lose: t('more in', 'mais em') }}
            />
          </Pair>
        </Cells>
        <div className="vxc-more">
          <Every race={race} />
          {choice && <Why kept={rows.length} choice={choice} />}
          <How told={race} />
        </div>
      </Panel>
      <VxcCall />
    </div>
  )
}
