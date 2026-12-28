import { Link } from 'react-router'
import { Button } from '../../kit/index.tsx'
import { Bold, Marked, Named, Underlined } from '../../kit/marks.tsx'
import { toolName } from '../../kit/tools.tsx'
import { Versatile } from '../../kit/versatile.tsx'
import { useLanguage } from '../use-language.ts'
import { PROGRAM, PROGRAM_PAGE } from '../../../src/data/program.ts'
import { bestOf } from '../five/numbers.ts'
import { Five } from '../five/five.tsx'
import { Board } from './board.tsx'
import type { Tool } from './data.server.ts'
import { USE } from './program-words.ts'
import type { Picking } from './use-pick.ts'
import { headline, noteOf, summaryOf } from './words.ts'

/** The first screen: a question, the two ways onward and the ruler that answers it. */
export function Hero({
  tools,
  waiting,
  repository,
  pick,
}: {
  tools: Tool[]
  waiting: string[]
  repository?: string
  pick: Picking
}) {
  const { language, t, path } = useLanguage()
  const question = t(
    'Do AI tools really make Claude cheaper?',
    'Ferramentas de IA deixam mesmo o Claude mais barato?',
  )
  const [before, under, between, word] = t(
    'Do AI tools |really| make Claude |cheaper',
    'Ferramentas de IA deixam |mesmo| o Claude mais |barato',
  ).split('|')
  const known = tools.some(({ tool }) => tool === pick.picked) || waiting.includes(pick.picked ?? '')
  const picked = known ? pick.picked : undefined
  const shown = tools.find(({ tool }) => tool === picked) ?? bestOf(tools)
  return (
    <section className="lp-hero">
      <p className="lp-by">
        <Versatile />
      </p>
      <h1 className="lp-stack lp-title">
        <span className="visually-hidden">{question}</span>
        <span aria-hidden="true" data-on={!picked || undefined}>
          {before}
          <Underlined>{under}</Underlined>
          {between}
          <Marked>{word}</Marked>?
        </span>
        {tools.map(({ tool, tone, answer }) => {
          const name = toolName(tool)
          const { before: lead, figure, after } = headline(language, name, answer)
          const [first, rest = ''] = lead.split(name)
          return (
            <span key={tool} aria-hidden="true" data-on={picked === tool || undefined}>
              {first}
              <Named>{name}</Named>
              {rest}
              <b className="k-words" data-tone={tone}>
                {figure}
              </b>
              {after}
            </span>
          )
        })}
        {waiting.map((tool) => (
          <span key={tool} aria-hidden="true" data-on={picked === tool || undefined}>
            <Named>{toolName(tool)}</Named>
            {t(': whole job not tested yet', ': tarefa inteira ainda sem teste')}.
          </span>
        ))}
      </h1>
      <div className="lp-stack lp-say">
        <p data-on={!picked || undefined}>
          {t(
            'Claude is an AI paid by use. Same job, with and without each tool.',
            'O Claude é uma IA paga pelo uso. A mesma tarefa, com e sem cada ferramenta.',
          )}{' '}
          <strong className="lp-sum">{summaryOf(language, tools)}</strong>
        </p>
        {tools.map(({ tool, answer, kept, href, tested }) => (
          <p key={tool} data-on={picked === tool || undefined}>
            <span className="lp-sr">{toolName(tool)}: </span>
            <Bold>
              {[noteOf(language, answer, kept[language], toolName(tool)), tested?.[language]]
                .filter(Boolean)
                .join(' ')}
            </Bold>{' '}
            <Link to={path(href)}>{t(`Open ${toolName(tool)}`, `Abrir ${toolName(tool)}`)}</Link>
          </p>
        ))}
        {waiting.map((tool) => (
          <p key={tool} data-on={picked === tool || undefined}>
            {t('It has no price of a whole job.', 'Ainda sem o preço de uma tarefa inteira.')}{' '}
            <Link to={path(`/ai/${tool}`)}>{t(`Open ${toolName(tool)}`, `Abrir ${toolName(tool)}`)}</Link>
          </p>
        ))}
      </div>
      <div className="lp-call">
        <p className="lp-doors">
          <Button primary icon="program" to={path(PROGRAM_PAGE)}>
            {USE[language]}
          </Button>
          <Button icon="flask" href={repository}>
            {t('Test your own tool', 'Teste sua ferramenta')}
          </Button>
        </p>
        <small>
          <b>{PROGRAM}</b>{' '}
          {t(
            'is our program: it calls each tool only where it wins.',
            'é o nosso programa: ele chama cada ferramenta só onde ela ganha.',
          )}
        </small>
      </div>
      <Board tools={tools} waiting={waiting} pick={pick} />
      {shown?.five && (
        <div className="lp-five">
          <Five
            of={shown.five}
            name={toolName(shown.tool)}
            lead={
              shown.tool === picked
                ? shown.what[language]
                : t(
                    'The best one so far. Point at another tool to see it.',
                    'A melhor até agora. Aponte outra ferramenta para ver.',
                  )
            }
            after={
              <Link to={path(shown.href)}>
                {t(`Open ${toolName(shown.tool)}`, `Abrir ${toolName(shown.tool)}`)}
              </Link>
            }
          />
        </div>
      )}
    </section>
  )
}
