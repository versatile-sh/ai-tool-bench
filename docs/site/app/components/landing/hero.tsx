import { Link } from 'react-router'
import { Bold, Marked, Underlined } from '../../kit/marks.tsx'
import { toolName } from '../../kit/tools.tsx'
import { Versatile } from '../../kit/versatile.tsx'
import { useLanguage } from '../use-language.ts'
import { PROGRAM_PAGE } from '../../../src/data/program.ts'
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
              <Marked>{name}</Marked>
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
            <Marked>{toolName(tool)}</Marked> {t('is still in test', 'ainda está em teste')}.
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
        {tools.map(({ tool, answer, kept, href }) => (
          <p key={tool} data-on={picked === tool || undefined}>
            <span className="lp-sr">{toolName(tool)}: </span>
            <Bold>{noteOf(language, answer, kept[language])}</Bold>{' '}
            <Link to={path(href)}>{t(`Open ${toolName(tool)}`, `Abrir ${toolName(tool)}`)}</Link>
          </p>
        ))}
        {waiting.map((tool) => (
          <p key={tool} data-on={picked === tool || undefined}>
            {t('No price of a whole job yet.', 'Ainda sem o preço de uma tarefa inteira.')}{' '}
            <Link to={path(`/ai/${tool}`)}>{t(`Open ${toolName(tool)}`, `Abrir ${toolName(tool)}`)}</Link>
          </p>
        ))}
      </div>
      <div className="lp-call">
        <Link className="lp-door lp-primary" to={path(PROGRAM_PAGE)} viewTransition>
          {USE[language]}
        </Link>
        <small>
          {t('one program, only the tools that win', 'um programa, só as ferramentas que ganham')}
        </small>
        <a href={repository}>{t('Test your own tool', 'Teste sua ferramenta')}</a>
      </div>
      <Board tools={tools} waiting={waiting} pick={pick} />
    </section>
  )
}
