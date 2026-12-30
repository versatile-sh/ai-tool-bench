import { Verdict } from '../../figures/figures.tsx'
import { vars } from '../../kit/cx.ts'
import { toolName } from '../../figures/tools.tsx'
import { Gauge } from '../gauge.tsx'
import { useSwing } from '../home/use-swing.ts'
import { useLanguage } from '../use-language.ts'
import type { Tool } from './data.server.ts'
import { reasonOf } from './reading.tsx'
import { figureOf, hasVerdict, verdictWord } from './words.ts'

/** The angle of the needle for a change of the price: 90 is no change, and cheaper lies to the left as in the list. */
export const leanOf = (change: number): number => 90 + Math.max(-100, Math.min(100, change)) * 0.5

/** The person of the logo, who pushes the needle to the change of the tool in view and cannot move an unproven one. */
export function Pusher({ of: { tool, tone, answer, rows, once } }: { of: Tool }) {
  const { language, t } = useLanguage()
  const proven = hasVerdict(tone)
  const { angle, pose } = useSwing(proven ? leanOf(answer.change) : 90, proven)
  const back = angle < 90
  const pasted = once && figureOf(language, { main: 'price', change: once.change })
  const why = proven
    ? reasonOf(language, { answer, rows })
    : pasted && t(`${pasted} only when pasted, and loses something`, `${pasted} só ao colar, e perde algo`)
  return (
    <div className="lp-pusher" data-tone={tone}>
      <div aria-hidden="true" style={vars({ '--side': back ? -1 : 1 })}>
        <Gauge at={back ? 180 - angle : angle} pose={{ ...pose, since: 90 }} />
      </div>
      <p>
        <b>{toolName(tool)}</b>
        <Verdict tone={proven ? tone : 'even'}>
          {proven ? figureOf(language, answer) : verdictWord(language, answer)}
        </Verdict>
        {why && <em>{why}</em>}
      </p>
    </div>
  )
}
