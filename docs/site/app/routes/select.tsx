import { data } from 'react-router'
import { PROGRAM } from '../../src/data/program.ts'
import { describedProgram } from '../../src/described.ts'
import { SOURCE } from '../../src/data/select.ts'
import { languageOf } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { select } from '../components/select/data.server.ts'
import { gains } from '../components/select/gains.server.ts'
import { Gains } from '../components/select/gains.tsx'
import { Hero } from '../components/select/hero.tsx'
import { PartsCard } from '../components/select/parts-card.tsx'
import { ASKED } from '../components/select/questions.tsx'
import { DOES, ELSE, PARTS } from '../components/select/words.ts'
import { wholes } from '../components/whole/data.server.ts'
import { WholeRow } from '../components/whole/whole.tsx'
import '../styles/select.css'
import type { Route } from './+types/select'

/** What our own tool calls today and the part that the address names; the first part has no address of its own. */
export function loader({ params }: { params: { part?: string } }) {
  const found = select()
  const [, ...named] = PARTS
  const part = named.find((id) => id === params.part)
  if (!found || (params.part && !part)) throw data(null, { status: 404 })
  return { ...found, gains: gains(), whole: wholes(), part }
}

const IN_SHORT = {
  en: 'AI tools for Claude Code, only where they win',
  'pt-br': 'ferramentas de IA no Claude Code, só onde ganham',
}

/** Localized title of our own tool, and what it is for search engines and AIs. */
export const meta = ({ location }: Route.MetaArgs) => {
  const { id } = languageOf(location.pathname)
  const about = `${DOES[id]} ${ELSE[id]}`
  return [
    ...pageMeta(location.pathname, `${PROGRAM}: ${IN_SHORT[id]}`, about),
    describedProgram(location.pathname, about, ASKED),
  ]
}

/** Our own program on two screens: where each tool wins or loses and what it does there, and one card that explains the rest. */
export default function SelectPage({ loaderData }: Route.ComponentProps) {
  const { gains: of, whole: all, ...found } = loaderData
  return (
    <div className="p-page p-cards ren">
      <Hero {...SOURCE} />
      <WholeRow of={all} />
      {of && <Gains of={of} all={found.counts.all} />}
      <PartsCard {...SOURCE} {...found} />
    </div>
  )
}
