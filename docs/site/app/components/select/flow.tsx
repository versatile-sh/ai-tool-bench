import { Mark, type Tone } from '../../kit/index.tsx'
import { small } from '../best/words.ts'
import { useLanguage } from '../use-language.ts'
import type { CallRow, Example, Select } from './data.server.ts'
import { Change, Goes, Tools } from './parts.tsx'
import { NAME, STANDINGS } from './words.ts'

const LOSES = new Set(['no-quality', 'loses-in-whole-jobs'])

const toneOf = ({ standing, reason }: CallRow): Tone =>
  standing === 'off' && LOSES.has(reason) ? 'bad' : STANDINGS[standing].tone

/** One way for the command: its number, and why it is or is not taken. */
function Way({ row, questions }: { row: CallRow; questions: number }) {
  const { t, language } = useLanguage()
  const { standing, passed, no, brief } = row
  const share = {
    part: passed / questions,
    said: t(`${passed} of ${questions} questions`, `${passed} de ${questions} perguntas`),
  }
  return (
    <li>
      <Goes to={row.to} tool={row.tool} />
      {brief ? <Change brief={brief} /> : <span />}
      <span className="sel-stands" data-tone={toneOf(row)}>
        <Mark is={toneOf(row)} share={standing === 'waits' ? share : undefined} />
        {standing === 'off' ? small(no[language]) : STANDINGS[standing].one[language]}
      </span>
    </li>
  )
}

type FlowProps = { example: Example; shown: boolean } & Pick<Select, 'tools' | 'questions'>

/** One command on its way: it comes in, our own tool looks at our tests, and the winner does it or it runs as it is. */
export function Flow({ example: { typed, rows }, shown, tools, questions }: FlowProps) {
  const { t, language } = useLanguage()
  const winner = rows.find(({ standing }) => standing === 'on')
  return (
    <div
      className="sel-flow"
      data-goes={winner ? 'winner' : 'itself'}
      data-shown={shown || undefined}
      aria-hidden={!shown || undefined}
    >
      <p className="sel-command">
        <span className="k-label">{t('A command comes in', 'Um comando chega')}</span>
        <code>{typed[language]}</code>
      </p>
      <i className="sel-wire" aria-hidden="true" />
      <div className="sel-program">
        <header>
          <p>
            <b>{NAME[language]}</b> {t('looks at our tests', 'olha os nossos testes')}
          </p>
          <Tools tools={tools} lit={rows.flatMap(({ tool }) => tool ?? [])} />
        </header>
        <ul className="sel-ways">
          {rows.map((row) => (
            <Way key={row.id} row={row} questions={questions} />
          ))}
        </ul>
      </div>
      <div className="sel-fork" aria-hidden="true">
        <i />
        <i />
        <i />
        <i />
        <i />
      </div>
      <ul className="sel-exits">
        <li data-taken={winner ? '' : undefined}>
          <span className="k-label">{t('Proven', 'Com prova')}</span>
          <b>{t('The winner does it', 'A que ganhou faz')}</b>
          <small>
            {winner ? winner.to[language] : t('none yet for this command', 'nenhuma ainda para este comando')}
          </small>
        </li>
        <li data-taken={winner ? undefined : ''}>
          <span className="k-label">{t('Not proven', 'Sem prova')}</span>
          <b>{t('It runs as it is', 'Roda como sempre')}</b>
          <small>{t('as if nothing were installed', 'como se nada estivesse instalado')}</small>
        </li>
      </ul>
    </div>
  )
}
