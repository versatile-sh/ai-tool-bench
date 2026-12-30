import {
  isRouteErrorResponse,
  Links,
  Meta,
  Outlet,
  Scripts,
  ScrollRestoration,
  useRouteError,
} from 'react-router'
import './layers.css'
import './styles/tokens.css'
import './styles/app.css'
import './styles/results.css'
import './styles/tests.css'
import './styles/tool.css'
import './styles/score.css'
import './figures/panel.css'
import './figures/tabs.css'
import './figures/fold.css'
import './figures/states.css'
import './figures/code.css'
import './figures/figures.css'
import './figures/duel.css'
import './figures/page.css'
import './figures/motion.css'
import './figures/program-mark.css'
import skin from './kit/matter/skin.webp?url'
import titleFont from './kit/fonts/space-grotesk.woff2?url'
import textFont from './kit/fonts/noto-sans-400.woff2?url'
import type { Route } from './+types/root'
import { copyOf } from '../src/i18n/index.ts'
import { languageOf } from '../src/languages.ts'
import { pageMeta } from '../src/meta.ts'
import { Button } from './kit/button.tsx'
import { clay } from './kit/clay-pieces.ts'
import { LinkProvider } from './kit/link.tsx'
import { themeScript } from './kit/theme.ts'
import { lastUsed } from './figures/last-used.ts'
import { pressThrough } from './figures/press-through.ts'
import { stylesAgainScript } from '../src/styles-again.ts'
import { Footer } from './components/footer.tsx'
import { Header } from './components/frame.tsx'
import { Problem } from './components/problem.tsx'
import { SiteLink } from './components/site-link.tsx'
import { USE_VXC, VXC_SITE } from './components/vxc/words.ts'
import { PROGRAM, PROGRAM_PAGE } from '../src/data/program.ts'
import { useLanguage } from './components/use-language.ts'

const icons = [
  { rel: 'icon', href: '/favicon.svg', type: 'image/svg+xml' },
  { rel: 'icon', href: '/favicon.ico', sizes: '32x32' },
  { rel: 'apple-touch-icon', href: '/apple-touch-icon.png' },
]

export const links: Route.LinksFunction = () => [
  ...icons,
  { rel: 'preload', href: skin, as: 'image', type: 'image/webp', fetchPriority: 'high' },
  ...[titleFont, textFont].map((href) => ({
    rel: 'preload',
    href,
    as: 'font',
    type: 'font/woff2',
    crossOrigin: 'anonymous' as const,
  })),
]

export const meta = ({ error, location }: Route.MetaArgs) => {
  const words = copyOf[languageOf(location.pathname).id].notFound
  return error ? pageMeta(location.pathname, words.title, words.lead) : []
}

const onPage = (page: HTMLElement | null): (() => void) => {
  const stops = [pressThrough(page), lastUsed(page)]
  return () => stops.forEach((stop) => stop?.())
}

export function Layout({ children }: { children: React.ReactNode }) {
  const { tag, copy, t, language, pathname, path } = useLanguage()
  const aboutVxc = `${pathname}/`.startsWith(`${path('/vxc')}/`)
  const failed = Boolean(useRouteError())
  const nav = [
    { to: '/ai', label: t('AI tools', 'Ferramentas de IA') },
    { to: '/skills', label: t('AI skills', 'Skills de IA') },
    { to: '/vxc', label: 'VXC' },
    { to: '/how', label: t('How we test', 'Como testamos') },
    { to: PROGRAM_PAGE, label: PROGRAM, own: true },
  ]
  return (
    <html lang={tag} data-product="bench" ref={onPage} suppressHydrationWarning>
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <meta name="theme-color" content="#f8f8f9" suppressHydrationWarning />
        <script dangerouslySetInnerHTML={{ __html: `${themeScript};${stylesAgainScript}` }} />
        <Meta />
        <Links />
      </head>
      <body>
        <a className="k-skip" href="#content">
          {copy.nav.skip}
        </a>
        <LinkProvider link={SiteLink}>
          <Header links={nav} outside={aboutVxc ? { href: VXC_SITE, label: USE_VXC[language] } : undefined} />
          <main id="content">{children}</main>
          {!failed && <Footer />}
        </LinkProvider>
        <ScrollRestoration />
        <Scripts />
      </body>
    </html>
  )
}

export default function App() {
  return <Outlet />
}

export function ErrorBoundary({ error }: Route.ErrorBoundaryProps) {
  const { copy, t, path } = useLanguage()
  const missing = isRouteErrorResponse(error) && error.status === 404
  const why = error instanceof Error ? error.message : ''
  return (
    <Problem
      piece={missing ? clay.unplugged : clay.cone}
      name={missing ? copy.notFound.title : t('Error', 'Erro')}
      say={missing ? copy.notFound.lead : why}
    >
      <Button main size="large" href={path('/ai')} icon="list-checks">
        {t('See the results', 'Ver os resultados')}
      </Button>
    </Problem>
  )
}
