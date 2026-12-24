import { Link } from 'react-router'
import { recordedWords } from '../../../src/data/first-part.ts'
import { State } from '../../kit/state.tsx'
import { displayTool, ToolIcon } from '../bench.tsx'
import { SmallGauge } from '../gauge.tsx'
import { Finding } from '../score/answer.tsx'
import { Picture } from '../score/picture.tsx'
import { isOpen, NAMES, shareOf, shortOf } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { HomeData, Reading } from './data.server.ts'
import { angleOf } from './swing.ts'

/** Starts the bars of a row as soon as any of the row touches the screen, so no row is met empty. */
function startBars(row: HTMLLIElement | null) {
  if (!row) return undefined
  const watcher = new IntersectionObserver(([entry]) => {
    if (!entry?.isIntersecting) return
    for (const bar of row.querySelectorAll('[data-unseen]')) bar.removeAttribute('data-unseen')
    watcher.disconnect()
  })
  watcher.observe(row)
  return () => watcher.disconnect()
}

/** One tool in one row: what it does, the answer in a line, and both sides of its two measures. */
function Row({ reading }: { reading: Reading }) {
  const { t, language, path } = useLanguage()
  const { tool, tone, word, answer, kept, what, href, card, measures } = reading
  const name = displayTool(tool)
  return (
    <li ref={startBars}>
      <div className="hf-result-name">
        <h3>
          <ToolIcon tool={tool} />
          <Link to={path(href)}>{name}</Link>
        </h3>
        <p>{what[language]}</p>
      </div>
      <div className="hf-needle" data-tone={tone}>
        <SmallGauge at={isOpen(answer) ? 90 : angleOf(answer.change)} still={isOpen(answer)} />
      </div>
      <div className="hf-answer">
        <State is={tone} share={shareOf(language, answer)}>
          {word[language]}
        </State>
        <p>
          <Finding answer={answer} said={shortOf(language, answer, kept[language])} />
        </p>
        {isOpen(answer) && answer.early && (
          <p className="hf-share">{recordedWords(language, answer.early)}</p>
        )}
        {answer.because && <p className="hf-because">{answer.because[language]}</p>}
      </div>
      {measures.map((id) => (
        <div key={id} className="hf-measure">
          <p className="k-label">
            {id === 'factsRead' ? t(`Kept: ${kept.en}`, `Mantidos: ${kept['pt-br']}`) : NAMES[id][language]}
          </p>
          <Picture
            card={card}
            main={id}
            name={name}
            note={id === 'right' ? answer.leftOut?.[language] : undefined}
          />
        </div>
      ))}
    </li>
  )
}

/** Every tool with a result, the most saving first, and the ones that still wait for one. */
export function Results({ tools, waiting }: Pick<HomeData, 'tools' | 'waiting'>) {
  const { t, path } = useLanguage()
  return (
    <section className="hf-section" id="found" aria-labelledby="hf-found">
      <header className="hf-head">
        <h2 id="hf-found">{t('What we found', 'O que achamos')}</h2>
        <p>
          {t(
            'Each tool, without it and with it. The red end of a bar is what gets lost.',
            'Cada ferramenta, sem e com ela. A ponta vermelha de uma barra é o que se perde.',
          )}
        </p>
      </header>
      <ol className="hf-results">
        {tools.map((reading) => (
          <Row key={reading.tool} reading={reading} />
        ))}
      </ol>
      {waiting.length > 0 && (
        <div className="hf-waiting">
          <p>
            {t(
              'No result yet, waiting for jobs with Claude:',
              'Sem resultado, esperando tarefas com o Claude:',
            )}
          </p>
          <ul>
            {waiting.map((tool) => (
              <li key={tool}>
                <Link to={path(`/ai/${tool}`)}>{displayTool(tool)}</Link>
              </li>
            ))}
          </ul>
        </div>
      )}
    </section>
  )
}
