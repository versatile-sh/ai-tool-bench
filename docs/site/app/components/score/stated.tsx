import type { Answer } from '../../../src/data/scorecard.ts'
import { toneOf, WITH_CATCH } from '../../../src/data/tone.ts'
import { State } from '../../figures/state.tsx'
import { useLanguage } from '../use-language.ts'
import { headlineOf, shareOf } from './words.ts'

/** Whether a tool pays off, on the ground of its colour, and beside a yes the yellow badge of a catch. */
export function Stated({ answer }: { answer: Answer }) {
  const { language } = useLanguage()
  const { tone, catch: caught } = toneOf(answer)
  return (
    <>
      <State is={tone} share={shareOf(language, answer)}>
        {headlineOf(answer)[language]}
      </State>
      {caught && (
        <>
          <span className="p-hidden">,</span> <State is="even">{WITH_CATCH[language]}</State>
        </>
      )}
    </>
  )
}
