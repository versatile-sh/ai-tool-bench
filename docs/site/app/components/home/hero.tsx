import { useState } from 'react'
import { Link } from 'react-router'
import { LITTLE } from '../../../src/data/loss.ts'
import { Mark } from '../../kit/state.tsx'
import { displayTool } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import type { Reading } from './data.server.ts'
import { Dial } from './dial.tsx'
import { isOpen, shareOf } from '../score/words.ts'
import { Shown } from './reading.tsx'

/** The question of the page, one dial that answers it for the tool that the visitor picks, and the ways on. */
export function Hero({ tools }: { tools: Reading[] }) {
  const { t, language, path } = useLanguage()
  const first =
    tools.find(
      ({ answer }) => answer.pays !== 'unproven' && answer.change < 0 && (answer.loss ?? 0) < LITTLE,
    ) ?? tools[0]
  const [picked, setPicked] = useState(first?.tool)
  const reading = tools.find(({ tool }) => tool === picked) ?? first
  if (!reading) return null
  return (
    <section className="hf-hero">
      <div className="hf-intro">
        <h1>{t('Does this tool move the needle?', 'Essa ferramenta mexe o ponteiro?')}</h1>
        <p className="hf-lead">
          {tools.every(({ card }) => card.model)
            ? t(
                'We give Claude the same job with and without each tool, and measure what changes.',
                'Damos ao Claude a mesma tarefa com e sem cada ferramenta e medimos o que muda.',
              )
            : t(
                'We compare what Claude would read without and with each tool.',
                'Comparamos o que o Claude leria sem e com cada ferramenta.',
              )}
        </p>
      </div>
      <fieldset className="hf-picker">
        <legend>{t('Pick a tool', 'Escolha uma ferramenta')}</legend>
        {tools.map(({ tool, tone, word, answer }) => (
          <label key={tool}>
            <input
              type="radio"
              name="hf-tool"
              value={tool}
              checked={tool === reading.tool}
              onChange={() => setPicked(tool)}
            />
            <span>{displayTool(tool)}</span>
            <span className="hf-dot" data-tone={tone}>
              <Mark is={tone} share={shareOf(language, answer)} />
            </span>
            <span className="hf-hidden">{word[language]}</span>
          </label>
        ))}
      </fieldset>
      <div className="hf-stage">
        <Dial
          change={reading.answer.change}
          proven={reading.answer.pays !== 'unproven' && !isOpen(reading.answer)}
          price={reading.answer.main === 'price'}
          tone={reading.figure}
        />
        <Shown reading={reading} />
      </div>
      <div className="hf-actions">
        <a className="k-button k-primary" href="#found">
          {t('See what we found', 'Ver o que achamos')}
        </a>
        <Link className="k-button" to={path('/how')}>
          {t('How we test', 'Como testamos')}
        </Link>
        <p className="hf-by">
          {t('By Versatile, with our own numbers.', 'Da Versatile, com números nossos.')}
        </p>
      </div>
    </section>
  )
}
