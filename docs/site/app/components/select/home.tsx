import { Button, whenSeen } from '../../kit/index.tsx'
import { vars } from '../../kit/vars.ts'
import { displayTool, ToolIcon } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import { Bench } from './bench.tsx'
import type { Select } from './data.server.ts'
import { TodayCounts } from './today.tsx'
import { PROGRAM_PAGE } from '../../../src/data/program.ts'
import { DOES, NAME, SEE } from './words.ts'
import './home.css'

/** How far below the first line each icon hangs, in pixels, so that the row stays loose. */
const DROPS = [10, 34, 0, 26, 8, 38, 16, 30, 4]
const STEP = 100
const [TOP, BOTTOM] = [10, 150]

const dropOf = (index: number): number => DROPS[index % DROPS.length] ?? 0

/** Every tool that it can call, each with a line that runs into the one program. */
function Joined({ tools }: { tools: string[] }) {
  const { language } = useLanguage()
  const middle = (tools.length * STEP) / 2
  return (
    <div className="sel-joined">
      <ul style={vars({ '--tools': tools.length })}>
        {tools.map((tool, index) => (
          <li key={tool} title={displayTool(tool)} style={vars({ '--drop': `${dropOf(index)}px` })}>
            <ToolIcon tool={tool} />
            <span className="hf-hidden">{displayTool(tool)}</span>
          </li>
        ))}
      </ul>
      <svg
        ref={whenSeen}
        viewBox={`0 0 ${tools.length * STEP} ${BOTTOM}`}
        preserveAspectRatio="none"
        aria-hidden="true"
        focusable="false"
      >
        {tools.map((tool, index) => {
          const [x, y] = [(index + 0.5) * STEP, dropOf(index) + TOP]
          return (
            <path
              key={tool}
              d={`M${x} ${y}C${x} ${BOTTOM * 0.7} ${middle} ${BOTTOM * 0.42} ${middle} ${BOTTOM}`}
            />
          )
        })}
      </svg>
      <p>{NAME[language]}</p>
    </div>
  )
}

type Shown = Pick<Select, 'counts' | 'near' | 'tools'>

/** Our own tool in one sentence, what came out for its calls and the way to its page. */
export function OneForAll({ counts, near, tools }: Shown) {
  const { language, path } = useLanguage()
  return (
    <section className="sel-plate" data-lit="" aria-labelledby="hf-select">
      <Joined tools={tools} />
      <h2 id="hf-select">{DOES[language]}</h2>
      <TodayCounts counts={counts} near={near} />
      <div className="sel-actions">
        <Button to={path(PROGRAM_PAGE)} primary>
          {SEE[language]}
        </Button>
      </div>
    </section>
  )
}

/** Where the results lead: our own tool for who wants to use the others, and the bench for who has one to test. */
export function OurTools({ ours }: { ours?: Shown | undefined }) {
  const { t } = useLanguage()
  return (
    <section
      className="hf-section"
      aria-label={t('What you can do with it', 'O que você pode fazer com isso')}
    >
      <div className="sel-two">
        {ours && <OneForAll {...ours} />}
        <Bench />
      </div>
    </section>
  )
}
