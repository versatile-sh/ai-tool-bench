import { data } from 'react-router'
import { REPOSITORY } from '../../src/data/select.ts'
import { languageOf } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { select } from '../components/select/data.server.ts'
import { Example } from '../components/select/example.tsx'
import { Hero } from '../components/select/hero.tsx'
import { Install } from '../components/select/install.tsx'
import { CallList } from '../components/select/list.tsx'
import { Questions } from '../components/select/questions.tsx'
import { Try } from '../components/select/try.tsx'
import { DOES, ELSE, NAME } from '../components/select/words.ts'
import '../styles/select.css'
import type { Route } from './+types/select'

/** What our own tool calls today; there is no such page before the benchmark has chosen. */
export function loader() {
  const found = select()
  if (!found) throw data(null, { status: 404 })
  return found
}

/** Localized title of our own tool. */
export const meta = ({ location }: Route.MetaArgs) => {
  const { id } = languageOf(location.pathname)
  return pageMeta(location.pathname, NAME[id], `${DOES[id]} ${ELSE[id]}`)
}

/** Our own program: what it is, an example, what it calls today, how one installs it and what people ask. */
export default function SelectPage({ loaderData }: Route.ComponentProps) {
  return (
    <div className="p-page p-cards sel">
      <Hero repository={REPOSITORY} />
      <Example {...loaderData} />
      <CallList {...loaderData} />
      <Try {...loaderData} />
      <Install repository={REPOSITORY} />
      <Questions />
    </div>
  )
}
