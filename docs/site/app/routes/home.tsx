import lightFont from '@fontsource/space-grotesk/files/space-grotesk-latin-300-normal.woff2?url'
import type { Route } from './+types/home'
import { languageOf } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { landingData } from '../components/landing/data.server.ts'
import { Landing } from '../components/landing/landing.tsx'
import { inTest } from '../components/next/data.server.ts'
import '../styles/landing.css'

export const loader = () => ({ landing: landingData(), inTest: inTest() })

export const links: Route.LinksFunction = () => [
  { rel: 'preload', href: lightFont, as: 'font', type: 'font/woff2', crossOrigin: 'anonymous' },
]

export const meta = ({ location }: Route.MetaArgs) =>
  languageOf(location.pathname).id === 'en'
    ? pageMeta(
        location.pathname,
        'Do AI tools really make Claude cheaper?',
        'The same job with and without each AI tool: what changes in price, right answers, time and reasoning, and what gets lost.',
      )
    : pageMeta(
        location.pathname,
        'Ferramentas de IA deixam mesmo o Claude mais barato?',
        'A mesma tarefa com e sem cada ferramenta de IA: o que muda no preço, nas respostas certas, no tempo e no raciocínio, e o que se perde.',
      )

/** The home of the site. */
export default function Home({ loaderData }: Route.ComponentProps) {
  return <Landing data={loaderData.landing} inTest={loaderData.inTest} />
}
