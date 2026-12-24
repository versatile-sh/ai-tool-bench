import { Part } from '../../kit/index.tsx'
import { useLanguage } from '../use-language.ts'
import type { Select } from './data.server.ts'
import { Flow } from './flow.tsx'
import { useTurns } from './use-turns.ts'

/** The picture: one command after the other goes its way, until the visitor picks one. */
export function Try({ examples, tools, questions }: Pick<Select, 'examples' | 'tools' | 'questions'>) {
  const { t, language } = useLanguage()
  const { picked, moves, watch, touch, pick, next } = useTurns(examples.map(({ id }) => id))
  if (examples.length === 0) return null
  return (
    <Part id="sel-try" title={t('Pick a command', 'Escolha um comando')}>
      <div className="sel-stage" ref={watch} onPointerDown={touch} onFocus={touch}>
        <fieldset className="sel-picker">
          <legend className="p-hidden">{t('Command', 'Comando')}</legend>
          {examples.map(({ id, typed }) => (
            <label key={id}>
              <input
                type="radio"
                name="sel-command"
                value={id}
                checked={id === picked}
                onChange={() => pick(id)}
              />
              <code>{typed[language]}</code>
              {moves && id === picked && <i className="sel-clock" onAnimationEnd={next} />}
            </label>
          ))}
        </fieldset>
        <div className="sel-flows">
          {examples.map((example) => (
            <Flow
              key={example.id}
              example={example}
              tools={tools}
              questions={questions}
              shown={example.id === picked}
            />
          ))}
        </div>
      </div>
    </Part>
  )
}
