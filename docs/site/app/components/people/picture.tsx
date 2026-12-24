import { vars } from '../../kit/vars.ts'
import { Icon } from '../bench.tsx'
import { useLanguage } from '../use-language.ts'
import type { Sign, Step } from './checks.ts'

const SIGNS: Record<Sign, string> = {
  hidden:
    'M4 4l16 16M10 5.4A9 9 0 0 1 12 5c5 0 8 4 9.5 7a16 16 0 0 1-2.6 3.6M6.6 6.9A15 15 0 0 0 2.5 12C4 15 7 19 12 19a9 9 0 0 0 4-1',
  bug: 'M8 10a4 4 0 0 1 8 0v5a4 4 0 0 1-8 0zM8 12.5h8M3 13h5m8 0h5M4.5 6.5 8.5 9.5m11-3-4 3M4.5 19.5l4-3m11 3-4-3',
  weak: 'M4 5h16v14H4zM13 5l-2.5 5 3.5 3-2.5 6',
  hole: 'M6 11h12v9H6zM9 11V7a3 3 0 0 1 5.8-1',
  slow: 'M12 4a8 8 0 1 0 0 16 8 8 0 0 0 0-16M12 8v4.5l3 1.5',
  question: 'M8.5 9a3.5 3.5 0 1 1 5 3.2c-1 .5-1.5 1.1-1.5 2.3M12 18.5h.01',
  fine: 'M5 12.5l4.5 4.5L19 7.5',
  stop: 'M9 6v12M15 6v12',
  note: 'M6 3h8l4 4v14H6zM14 3v4h4M9 12h6M9 16h6',
  word: 'M5 8V5h14v3M12 5v14M9 19h6',
  fact: 'M6 11h12v9H6zM9 11V8a3 3 0 0 1 6 0v3',
  data: 'M8 4H6v6l-2 2 2 2v6h2M16 4h2v6l2 2-2 2v6h-2M10 10l4 4m0-4-4 4',
  more: 'M12 5v14M5 12h14',
  loading: 'M12 4v4M12 16v4M4 12h4M16 12h4M6.5 6.5l2.5 2.5M15 15l2.5 2.5',
  empty: 'M5 5h4M15 5h4v4M19 15v4h-4M9 19H5v-4M5 9V5',
  error: 'M12 4 3 20h18zM12 10v4M12 17h.01',
  full: 'M5 5h14v14H5zM5 10h14M10 10v9',
}

const ONE_ROW = 3

const signAt = ({ sign }: Step, index: number): Sign => (Array.isArray(sign) ? sign[index]! : sign)

/** The set-up of a test: a mark for each thing in it, brighter when the skill must find it or get it right. */
export function Picture({ steps }: { steps: Step[] }) {
  const { language } = useLanguage()
  return (
    <ul className="skill-picture">
      {steps.map((step) => {
        const count = step.count ?? 1
        return (
          <li key={step.label.en} data-goal={step.goal || undefined}>
            {step.after && <Icon name="arrow" />}
            <span
              className="skill-marks"
              aria-hidden="true"
              style={vars({ '--row': count > ONE_ROW ? Math.ceil(count / 2) : count })}
            >
              {Array.from({ length: count }, (_, index) => (
                <i key={index}>
                  {step.texts?.[index] ?? (
                    <svg viewBox="0 0 24 24">
                      <path d={SIGNS[signAt(step, index)]} />
                    </svg>
                  )}
                </i>
              ))}
            </span>
            <span className="skill-caption">
              {step.count !== undefined && <b>{step.count}</b>} {step.label[language]}
            </span>
          </li>
        )
      })}
    </ul>
  )
}
