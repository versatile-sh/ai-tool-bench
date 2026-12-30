import type { ReactNode } from 'react'
import { int, percent } from '../../../src/format.ts'
import { Cells, Panel } from '../../figures/panel.tsx'
import { Words, type Tone } from '../../figures/state.tsx'
import { vars } from '../../kit/cx.ts'
import { displayTool } from '../bench.tsx'
import { Glyph } from '../home/icons.tsx'
import { Roll } from '../roll.tsx'
import { useLanguage } from '../use-language.ts'
import type { Fair as FairData } from './how.server.ts'
import { More } from './more.tsx'

function Guard({ title, text, children }: { title: string; text: string; children: ReactNode }) {
  return (
    <div className="how-guard">
      <div className="how-guard-picture">{children}</div>
      <h2>{title}</h2>
      <p>{text}</p>
    </div>
  )
}

/** Two sets of jobs: each joins its own two sides, and nothing joins the sets. */
function SameJobs() {
  const { t } = useLanguage()
  return (
    <div className="how-same" aria-hidden="true">
      {(['rtk', 'toon'] as const).map((tool, index) => (
        <p key={tool} data-tool={tool}>
          <small>{t(`Jobs ${'AB'[index]}`, `Tarefas ${'AB'[index]}`)}</small>
          <span className="k-slab">{t('without', 'sem')}</span>
          <span className="k-slab" data-tone="pigment">
            {t('with', 'com')}
          </span>
        </p>
      ))}
    </div>
  )
}

/** Two machines with nothing in them; the tool is the only thing that one of them has more. */
function Machines() {
  const { t } = useLanguage()
  return (
    <div className="how-pair" aria-hidden="true">
      {[false, true].map((own) => (
        <p key={String(own)} className="k-slab">
          <Glyph name="agent" />
          <span>{own ? t('with', 'com') : t('without', 'sem')}</span>
          {own && <i className="k-tile" data-tone="pigment" />}
        </p>
      ))}
    </div>
  )
}

/** The same agent three times: alone, with a text that asks for nothing, and with the tool. */
function Nothing() {
  const { t } = useLanguage()
  const sides = [
    { id: 'alone', name: t('alone', 'sozinho'), adds: 0 },
    { id: 'empty', name: t('neutral text', 'texto neutro'), adds: 1 },
    { id: 'own', name: t('the tool', 'a ferramenta'), adds: 1, clay: 'pigment' as const },
  ]
  return (
    <ul className="how-weights" aria-hidden="true">
      {sides.map((side) => (
        <li key={side.id}>
          <Glyph name="agent" />
          <Roll share={side.adds} clay={side.clay} />
          <span>{side.name}</span>
        </li>
      ))}
    </ul>
  )
}

type Bar = {
  key: string
  name: string
  value: string
  share: number
  tool?: string | undefined
  tone?: Tone
}

function Bars({ rows }: { rows: Bar[] }) {
  return (
    <dl className="how-bars">
      {rows.map((row) => (
        <div key={row.key}>
          <dt>{row.name}</dt>
          <dd>{row.tone ? <Words is={row.tone}>{row.value}</Words> : row.value}</dd>
          <dd aria-hidden="true">
            <Roll share={row.share} clay={row.tool ? 'pigment' : 'block'} />
          </dd>
        </div>
      ))}
    </dl>
  )
}

/** Every comparison with the original in three groups, each as wide as its count. */
function Tally({ results }: { results: FairData['results'] }) {
  const { t, language } = useLanguage()
  const parts = [
    { id: 'less', tone: 'good', count: results.saved, name: t('used less', 'gastou menos') },
    { id: 'open', tone: 'even', count: results.open, name: t('no clear difference', 'sem diferença clara') },
    { id: 'more', tone: 'bad', count: results.cost, name: t('used more', 'gastou mais') },
  ]
  return (
    <div className="how-tally">
      <dl>
        {parts.map((part) => (
          <div key={part.id}>
            <dt>{part.name}</dt>
            <dd>{int(language, part.count)}</dd>
          </div>
        ))}
      </dl>
      <p className="k-groove" aria-hidden="true">
        {parts.map((part) => (
          <i key={part.id} data-tone={part.tone} style={vars({ '--count': part.count })} />
        ))}
      </p>
    </div>
  )
}

/** The table of what the two machines share, for a single command and for a whole job. */
function Rooms() {
  const { t } = useLanguage()
  const rows: [string, string, string][] = [
    [t('Computer', 'Computador'), t('new container', 'container novo'), t('new container', 'container novo')],
    [t('Home folder', 'Pasta pessoal'), t('empty', 'vazia'), t('empty', 'vazia')],
    [t('Our settings', 'Nossos ajustes'), t('none', 'nenhum'), t('none', 'nenhum')],
    [t('Memory', 'Memória'), t('none', 'nenhuma'), t('switched off', 'desligada')],
    [t('Network', 'Rede'), t('off', 'desligada'), t('no web search', 'sem busca na web')],
    [
      t('Files', 'Arquivos'),
      t('the same, read only', 'os mesmos, só leitura'),
      t('a copy each', 'uma cópia para cada'),
    ],
    [
      t('Start', 'Início'),
      t('several times, two orders', 'várias vezes, em duas ordens'),
      t('together, mixed order', 'juntos, ordem sorteada'),
    ],
  ]
  return (
    <table className="how-rooms">
      <thead>
        <tr>
          <td />
          <th scope="col">{t('One command', 'Um comando')}</th>
          <th scope="col">{t('A job with Claude', 'Uma tarefa com o Claude')}</th>
        </tr>
      </thead>
      <tbody>
        {rows.map(([name, command, job]) => (
          <tr key={name}>
            <th scope="row">{name}</th>
            <td>{command}</td>
            <td>{job}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}

/** Six drawings of what keeps a wrong winner out, and the details on demand. */
export function Fair({ data }: { data: FairData }) {
  const { t, language } = useLanguage()
  const { kept, simple, results } = data
  const top = simple ? Math.max(Math.abs(simple.tool.typical), Math.abs(simple.simple.typical), 1) : 1
  return (
    <Panel
      foot={<a href={data.links.rules}>{t('Every rule, written out', 'Todas as regras por escrito')}</a>}
    >
      <Cells columns={3}>
        <Guard
          title={t('Only the same jobs', 'Só as mesmas tarefas')}
          text={t('Different jobs are never ranked.', 'Tarefas diferentes nunca entram num ranking.')}
        >
          <SameJobs />
        </Guard>
        <Guard
          title={t('An empty machine', 'Uma máquina vazia')}
          text={t('Nothing of our computers gets in.', 'Nada dos nossos computadores entra.')}
        >
          <Machines />
        </Guard>
        <Guard
          title={t('A tool that does nothing', 'Uma ferramenta que não faz nada')}
          text={t('Any added text changes a job.', 'Qualquer texto a mais muda uma tarefa.')}
        >
          <Nothing />
        </Guard>
        {simple ? (
          <Guard
            title={t('The cheap alternative', 'A alternativa barata')}
            text={t('Could something simple do it too?', 'Algo simples também resolveria?')}
          >
            <Bars
              rows={[simple.tool, simple.simple].map((change, index) => ({
                key: String(index),
                name: displayTool(change.name[language]),
                value: percent(language, change.typical),
                share: Math.abs(change.typical) / top,
                tool: index === 0 ? change.tool : undefined,
              }))}
            />
          </Guard>
        ) : (
          <div />
        )}
        {kept.length > 0 ? (
          <Guard
            title={t('Complete, or no win', 'Completo, ou não ganha')}
            text={t('Shorter but incomplete is no win.', 'Mais curto e incompleto não é vitória.')}
          >
            <Bars
              rows={kept.map((side) => ({
                key: side.id,
                name: displayTool(side.name[language]),
                value: t(
                  `${int(language, side.passed)} of ${int(language, side.total)}`,
                  `${int(language, side.passed)} de ${int(language, side.total)}`,
                ),
                share: side.passed / side.total,
                tool: side.tool,
                tone: side.passed < side.total ? 'bad' : 'good',
              }))}
            />
          </Guard>
        ) : (
          <div />
        )}
        <Guard
          title={t('Losses shown like gains', 'Perdas ao lado dos ganhos')}
          text={t('Same place, same size.', 'Mesmo lugar, mesmo tamanho.')}
        >
          <Tally results={results} />
        </Guard>
      </Cells>
      <More title={t('What the two machines share', 'O que as duas máquinas têm igual')}>
        <Rooms />
        <p>
          {t(
            'We plant marks on our own computer, in settings, memory and folders, and look for them in every request of Claude. None may appear.',
            'Plantamos marcas no nosso próprio computador, em ajustes, memória e pastas, e procuramos por elas em cada pedido do Claude. Nenhuma pode aparecer.',
          )}
        </p>
      </More>
      <More title={t('When quality counts as kept', 'Quando a qualidade conta como mantida')}>
        <p>
          {t(
            'One step: every piece of information of the original must still be there.',
            'Um passo: cada informação do original precisa continuar lá.',
          )}
        </p>
        <p>
          {t(
            'Jobs with Claude: a loss of 10 points or more must be ruled out. This limit is the same in every test.',
            'Tarefas com o Claude: uma perda de 10 pontos ou mais precisa estar descartada. Este limite é igual em todo teste.',
          )}
        </p>
      </More>
    </Panel>
  )
}
