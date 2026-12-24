import { Link } from 'react-router'
import type { ComponentType } from 'react'
import type { Recorded } from '../../../src/data/recorded.ts'
import type { Words } from '../../../src/data/status.ts'
import { useLanguage } from '../use-language.ts'
import { useClaude } from './claude.ts'
import { Judged, Kept, Twice } from './drawings.tsx'

const STEPS: { drawing: ComponentType; name: Words; said: Words }[] = [
  {
    drawing: Twice,
    name: { en: 'The same work, twice', 'pt-br': 'O mesmo trabalho, duas vezes' },
    said: {
      en: 'Once as it is, once with the tool. Nothing else changes.',
      'pt-br': 'Uma vez como é, outra com a ferramenta. Nada mais muda.',
    },
  },
  {
    drawing: Kept,
    name: { en: 'Every output is kept', 'pt-br': 'Toda saída é guardada' },
    said: {
      en: 'Each text and each number is a plain file that you can open.',
      'pt-br': 'Cada texto e cada número é um arquivo simples que você pode abrir.',
    },
  },
  {
    drawing: Judged,
    name: { en: 'Count, then judge', 'pt-br': 'Contar, depois julgar' },
    said: {
      en: 'What got shorter, what got lost, and whether it is more than chance.',
      'pt-br': 'O que encurtou, o que se perdeu e se é mais do que acaso.',
    },
  },
]

/** The three steps of a test and what it measures, today and once whole jobs have results. */
export function Method({ claude }: { claude: Recorded }) {
  const { t, language, path } = useLanguage()
  const done = useClaude(claude)
  return (
    <section className="hf-section" aria-labelledby="hf-how">
      <header className="hf-head">
        <h2 id="hf-how">{t('How we test', 'Como testamos')}</h2>
      </header>
      <ol className="hf-steps">
        {STEPS.map(({ drawing: Drawing, name, said }) => (
          <li key={name.en}>
            <Drawing />
            <h3>{name[language]}</h3>
            <p>{said[language]}</p>
          </li>
        ))}
      </ol>
      <dl className="hf-measured">
        <div>
          <dt>{t('Measured today', 'Medido hoje')}</dt>
          <dd>
            {t(
              'The text Claude has to read, and the facts that are still in it.',
              'O texto que o Claude precisa ler e os fatos que continuam nele.',
            )}
            {done.ran &&
              t(
                ` And whole jobs with Claude for ${done.names}: right answers, price, time, reasoning and requests, in ${done.sessions} sessions so far.`,
                ` E tarefas inteiras com o Claude para ${done.names}: respostas certas, preço, tempo, raciocínio e chamadas, em ${done.sessions} sessões até agora.`,
              )}
          </dd>
        </div>
        {!done.ran && (
          <div>
            <dt>{t('Waiting for whole jobs', 'Esperando tarefas inteiras')}</dt>
            <dd>
              {t(
                'Right answers, time, reasoning, price, requests, tool uses and text written.',
                'Respostas certas, tempo, raciocínio, preço, chamadas, usos de ferramenta e texto escrito.',
              )}
            </dd>
          </div>
        )}
        {done.gaps && done.ran && (
          <div>
            <dt>{t('Still missing', 'O que ainda falta')}</dt>
            <dd>{done.gaps}</dd>
          </div>
        )}
      </dl>
      <p className="hf-after">
        <Link to={path('/how')}>{t('How each one is measured', 'Como cada uma é medida')}</Link>
      </p>
    </section>
  )
}
