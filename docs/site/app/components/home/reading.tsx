import { Link } from 'react-router'
import { recordedWords } from '../../../src/data/first-part.ts'
import { State } from '../../kit/state.tsx'
import { displayTool } from '../bench.tsx'
import { Finding } from '../score/answer.tsx'
import { isOpen, shortOf } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Reading } from './data.server.ts'

/** The number under the gauge with its verdict: how far it moved and what got lost on the way. */
export function Shown({ reading }: { reading: Reading }) {
  const { t, language, path } = useLanguage()
  const { tool, tone, word, answer, kept, href } = reading
  const said = shortOf(language, answer, kept[language])
  const open = isOpen(answer)
  const proven = answer.pays !== 'unproven' && !open
  return (
    <div className="hf-reading" aria-live="polite">
      <p className="hf-value" data-tone={proven ? undefined : tone} data-word={!proven || undefined}>
        {proven ? (
          <Finding answer={answer} said={{ before: '', figure: said.figure, after: '' }} />
        ) : (
          word[language]
        )}
      </p>
      <p className="hf-run">
        <b>{displayTool(tool)}</b>
        {reading.card.model
          ? t(': whole jobs by Claude', ': tarefas inteiras com o Claude')
          : t(': one text, no model', ': um texto, sem modelo')}
        {open && answer.early && ` · ${recordedWords(language, answer.early)}`}
      </p>
      <p className="hf-said">
        {proven && <State is={tone}>{word[language]}</State>}
        <span>
          <Finding
            answer={answer}
            said={proven ? { ...said, before: '', figure: '', after: said.after.trimStart() } : said}
          />
        </span>
      </p>
      {answer.because && <p className="hf-because">{answer.because[language]}</p>}
      <Link to={path(href)}>
        {t(`Every number of ${displayTool(tool)}`, `Todos os números do ${displayTool(tool)}`)}
      </Link>
    </div>
  )
}
