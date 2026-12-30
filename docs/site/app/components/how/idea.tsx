import type { ReactNode } from 'react'
import { Icon } from '../../kit/icon.tsx'
import { Badge } from '../../kit/marks.tsx'
import { Facts } from '../../kit/page.tsx'
import { Panel } from '../../figures/panel.tsx'
import { MEASURE_IDS } from '../../../src/data/scorecard.ts'
import { displayTool } from '../bench.tsx'
import { Glyph } from '../home/icons.tsx'
import { NAMES } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import { HIDDEN, KINDS } from './claude.ts'
import type { Plan } from './how.server.ts'
import { More } from './more.tsx'
import { Fixed } from './pairs.tsx'

const HEIGHT = 340
const MIDDLE = HEIGHT / 2
const SIDES = [38, 126, 214, 302]

/** The lines between two steps: one to one, one to each machine, or each machine to one. */
function Lines({ shape }: { shape: 'split' | 'join' | 'straight' }) {
  const paths = {
    split: SIDES.map((y) => `M0 ${MIDDLE}C50 ${MIDDLE} 50 ${y} 100 ${y}`),
    join: SIDES.map((y) => `M0 ${y}C50 ${y} 50 ${MIDDLE} 100 ${MIDDLE}`),
    straight: [`M0 ${MIDDLE}H100`],
  }[shape]
  return (
    <svg
      className="how-lines"
      viewBox={`0 0 100 ${HEIGHT}`}
      preserveAspectRatio="none"
      aria-hidden="true"
      focusable="false"
    >
      {paths.map((path) => (
        <path key={path} d={path} />
      ))}
    </svg>
  )
}

function Stage({
  title,
  lines,
  children,
}: {
  title: string
  lines?: 'split' | 'join' | 'straight'
  children: ReactNode
}) {
  return (
    <li>
      <h2>{title}</h2>
      <div>
        {lines && <Lines shape={lines} />}
        {children}
      </div>
    </li>
  )
}

/** One job from its text to its numbers: a fresh machine for each side, hidden tests, and what the record gives. */
function Method({ plan }: { plan: Plan }) {
  const { t, language } = useLanguage()
  return (
    <ol className="how-method">
      <Stage title={t('The same job', 'A mesma tarefa')}>
        <ul className="how-pick">
          {KINDS.map((kind) => (
            <li key={kind.id}>
              <b>{kind.name[language]}</b>
              {kind.what[language]}
            </li>
          ))}
        </ul>
      </Stage>
      <Stage title={t('One empty machine each', 'Uma máquina vazia para cada')} lines="split">
        <ul className="how-machines">
          <li className="k-slab">
            <Glyph name="agent" />
            {t('Claude alone', 'Claude sozinho')}
          </li>
          <li className="k-slab" data-tone="pigment">
            <Glyph name="agent" />
            {t('with the tool', 'com a ferramenta')}
          </li>
          <li className="k-slab">
            <Glyph name="agent" />
            {t('with a tool that does nothing', 'com uma ferramenta que não faz nada')}
          </li>
          <li className="k-slab">
            <Glyph name="agent" />
            {t('with one plain sentence', 'com uma frase simples')}
          </li>
        </ul>
      </Stage>
      <Stage title={t('Hidden tests', 'Testes ocultos')} lines="join">
        <div className="how-judge">
          <ul>
            {HIDDEN.map((group) => (
              <li key={group.id}>
                <Icon name="check" />
                {group.name[language]}
              </li>
            ))}
          </ul>
          <p>{t('Claude never sees them.', 'O Claude nunca vê os testes.')}</p>
        </div>
      </Stage>
      <Stage title={t('The record', 'O registro')} lines="straight">
        <div className="how-record">
          <ul>
            {MEASURE_IDS.map((id) => (
              <li key={id}>{NAMES[id][language]}</li>
            ))}
          </ul>
          {!plan.done && <Badge tone="wait">{t('No result yet', 'Sem resultado ainda')}</Badge>}
        </div>
      </Stage>
    </ol>
  )
}

/** The picture of one job with Claude, how many there are, and the reasons on demand. */
export function IdeaTab({ plan }: { plan: Plan }) {
  const { t, tag } = useLanguage()
  const drawn = new Intl.ListFormat(tag, { type: 'conjunction' }).format(plan.tools.map(displayTool))
  return (
    <Panel>
      <Method plan={plan} />
      <p className="how-holds">
        {t(
          `This drawing is the test of ${drawn}. Each other tool has its own plan.`,
          `Este desenho é o teste de ${drawn}. Cada outra ferramenta tem o seu plano.`,
        )}
      </p>
      <Fixed plan={plan} />
      <More title={t('Why these sides', 'Por que estes lados')}>
        <Facts
          items={[
            [
              t('Alone', 'Sozinho'),
              t(
                'The start. Everything else is compared with it.',
                'O ponto de partida. O resto é comparado com ele.',
              ),
            ],
            [
              t('The tool', 'A ferramenta'),
              t(
                'The newest version when the plan was written, installed with the commands of its own documentation.',
                'A versão mais nova no dia do plano, instalada com os comandos da própria documentação.',
              ),
            ],
            [
              t('Does nothing', 'Não faz nada'),
              t(
                'Any text added to an agent changes its work a little. This side shows how much.',
                'Qualquer texto a mais num agente muda um pouco o trabalho dele. Este lado mostra quanto.',
              ),
            ],
            [
              t('One sentence', 'Uma frase'),
              t(
                'The cheapest thing that could replace a tool: “Follow YAGNI principles, and prefer one-liner solutions.”',
                'A coisa mais barata que poderia substituir uma ferramenta: “Follow YAGNI principles, and prefer one-liner solutions.”',
              ),
            ],
          ]}
        />
      </More>
      <More title={t('How price and time are read', 'Como preço e tempo são lidos')}>
        <p>
          {t(
            'The price comes from the tokens in the record, at the list price of the model. A run that fails still counts, because somebody paid for it.',
            'O preço vem dos tokens no registro, pelo preço de tabela do modelo. Uma rodada que falha também conta, porque alguém pagou por ela.',
          )}
        </p>
        <p>
          {t(
            'The sides of one job start together, in a random order, so a slow hour touches all of them.',
            'Os lados de uma tarefa começam juntos, em ordem sorteada, então uma hora lenta atinge todos.',
          )}
        </p>
        <p>
          {t(
            'Times count only when the computer is not busy. A disturbed round loses its times on every side.',
            'O tempo só conta com o computador livre. Uma rodada perturbada perde os tempos em todos os lados.',
          )}
        </p>
        {plan.file && <a href={plan.file}>{t('The whole plan', 'O plano inteiro')}</a>}
      </More>
    </Panel>
  )
}
