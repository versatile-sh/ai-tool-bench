import { isRouteErrorResponse, Links, Meta, Outlet, Scripts, ScrollRestoration } from 'react-router'
import './styles/fonts.css'
import './styles/tokens.css'
import './kit/marks.css'
import './styles/app.css'
import './styles/results.css'
import './styles/tests.css'
import './styles/tool.css'
import './styles/score.css'
import displayFont from '@fontsource/space-grotesk/files/space-grotesk-latin-500-normal.woff2?url'
import lightFont from '@fontsource/space-grotesk/files/space-grotesk-latin-300-normal.woff2?url'
import textFont from '@fontsource/noto-sans/files/noto-sans-latin-400-normal.woff2?url'
import boldFont from '@fontsource/noto-sans/files/noto-sans-latin-600-normal.woff2?url'
import numberFont from './fonts/jetbrains-mono-numbers.woff2?url'
import type { Route } from './+types/root'
import { copyOf } from '../src/i18n/index.ts'
import { languageOf } from '../src/languages.ts'
import { pageMeta } from '../src/meta.ts'
import { Button, PageHead } from './kit/index.tsx'
import { lastUsed } from './kit/last-used.ts'
import { pressThrough } from './kit/press-through.ts'
import { stylesAgainScript } from '../src/styles-again.ts'
import { themeScript } from '../src/theme.ts'
import { Footer } from './components/footer.tsx'
import { Header } from './components/frame.tsx'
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
  ...[displayFont, lightFont, textFont, boldFont, numberFont].map((href) => ({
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
  const nav = [
    { to: '/ai', label: t('AI tools', 'Ferramentas de IA'), short: t('', 'Ferramentas') },
    { to: '/skills', label: t('AI skills', 'Skills de IA'), short: t('', 'Skills') },
    { to: '/vxc', label: 'VXC' },
    { to: '/how', label: t('How we test', 'Como testamos') },
    { to: PROGRAM_PAGE, label: PROGRAM, own: true },
  ]
  return (
    <html lang={tag} ref={onPage} suppressHydrationWarning>
      <head>
        <meta charSet="utf-8" />
        <meta name="viewport" content="width=device-width, initial-scale=1" />
        <meta name="theme-color" content="#ffffff" />
        <script dangerouslySetInnerHTML={{ __html: themeScript + stylesAgainScript }} />
        <Meta />
        <Links />
      </head>
      <body>
        <a className="skip-link" href="#content">
          {copy.nav.skip}
        </a>
        <Header links={nav} outside={aboutVxc ? { href: VXC_SITE, label: USE_VXC[language] } : undefined} />
        <main id="content">{children}</main>
        <Footer />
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
  return (
    <div className="p-page">
      <PageHead
        name={missing ? copy.notFound.title : t('Error', 'Erro')}
        say={missing ? copy.notFound.lead : error instanceof Error ? error.message : ''}
      >
        <Button to={path('/ai')} icon="list-checks">
          {t('See the results', 'Ver os resultados')}
        </Button>
      </PageHead>
    </div>
  )
}
