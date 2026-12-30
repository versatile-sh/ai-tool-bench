import { ProgramMark } from '../../figures/program-mark.tsx'
import { Button } from '../../kit/button.tsx'
import { clay } from '../../kit/clay-pieces.ts'
import { Clay } from '../../kit/clay.tsx'
import { FirstWords, Marked, Underlined } from '../../kit/marks.tsx'
import { useLanguage } from '../use-language.ts'
import { PROGRAM, PROGRAM_PAGE } from '../../../src/data/program.ts'
import { bestOf } from '../five/numbers.ts'
import { Board } from './board.tsx'
import type { Tool } from './data.server.ts'
import { USE } from './program-words.ts'
import { Seen } from './seen.tsx'
import type { Picking } from './use-pick.ts'
import { summaryOf } from './words.ts'

/** The first screen: a question, the two ways onward and the list that answers it. */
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
  const [before, under, between, word] = t(
    'Do AI tools |really| make Claude |cheaper',
    'Ferramentas de IA deixam |mesmo| o Claude mais |barato',
  ).split('|')
  const shown = tools.find(({ tool }) => tool === pick.picked) ?? bestOf(tools)
  return (
    <section className="lp-hero">
      <Clay className="lp-clay" piece={clay.gauge} size="clamp(7rem, 14vw, 10rem)" first arrives />
      <a className="lp-by" href="https://versatile.sh">
        <FirstWords>benchmark</FirstWords>
      </a>
      <h1 className="lp-title">
        {before}
        <Underlined>{under}</Underlined>
        {between}
        <Marked>{word}</Marked>?
      </h1>
      <p className="lp-say">
        {t(
          'Claude is an AI paid by use. Same job, with and without each tool.',
          'O Claude é uma IA paga pelo uso. A mesma tarefa, com e sem cada ferramenta.',
        )}{' '}
        <strong className="lp-sum">{summaryOf(language, tools)}</strong>
      </p>
      <div className="lp-call">
        <p className="lp-doors">
          <Button main size="large" href={path(PROGRAM_PAGE)}>
            <ProgramMark />
            {USE[language]}
          </Button>
          <Button size="large" icon="flask" href={repository}>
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
      <div className="lp-pair">
        <Board tools={tools} waiting={waiting} pick={pick} shown={shown} />
        {shown && <Seen of={shown} picked={shown.tool === pick.picked} />}
      </div>
    </section>
  )
}
