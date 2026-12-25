import { State, type Tone } from '../kit/index.tsx'
import './badges.css'

/** What came out in one badge, with a second one only beside a gain with a catch. */
export const Badges = ({ of }: { of: { tone: Tone; text: string }[] }) => (
  <span className="badges">
    {of.map(({ tone, text }) => (
      <State key={text} is={tone}>
        {text}
      </State>
    ))}
  </span>
)
