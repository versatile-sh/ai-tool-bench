import { data } from 'react-router'
import { PROGRAM } from '../../src/data/program.ts'
import { SOURCE } from '../../src/data/select.ts'
import { languageOf } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { select } from '../components/select/data.server.ts'
import { Hero } from '../components/select/hero.tsx'
import { PartsCard } from '../components/select/parts-card.tsx'
import { Verdicts } from '../components/select/verdicts.tsx'
import { verdicts } from '../components/select/verdicts.server.ts'
import { DOES, ELSE, PARTS } from '../components/select/words.ts'
import '../styles/select.css'
import type { Route } from './+types/select'

/** What our own tool calls today and the part that the address names; the first part has no address of its own. */
export function loader({ params }: { params: { part?: string } }) {
  const found = select()
  const [, ...named] = PARTS
  const part = named.find((id) => id === params.part)
  if (!found || (params.part && !part)) throw data(null, { status: 404 })
  return { ...found, verdicts: verdicts(), part }
}

/** Localized title of our own tool. */
export const meta = ({ location }: Route.MetaArgs) => {
  const { id } = languageOf(location.pathname)
  return pageMeta(location.pathname, PROGRAM, `${DOES[id]} ${ELSE[id]}`)
}

/** Our own program on two screens: what it calls, asks about and never calls, and one card that explains the rest. */
export default function SelectPage({ loaderData }: Route.ComponentProps) {
  const { verdicts: of, ...found } = loaderData
  return (
    <div className="p-page p-cards ren">
      <Hero {...SOURCE} />
      {of && <Verdicts of={of} all={found.counts.all} />}
      <PartsCard {...SOURCE} {...found} />
    </div>
  )
}
