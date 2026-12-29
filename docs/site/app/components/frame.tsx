import { Link, NavLink } from 'react-router'
import { languages, pathIn } from '../../src/languages.ts'
import { suites } from '../../src/suites.ts'
import { switchTheme } from '../../src/theme.ts'
import { Phosphor } from '../kit/phosphor.tsx'
import { ProgramMark } from '../kit/program-mark.tsx'
import { Word } from './logo.tsx'
import { useLanguage } from './use-language.ts'

const [first] = suites

/** Both languages side by side, the one of the page pressed in. */
function Languages() {
  const { language, pathname, t } = useLanguage()
  return (
    <div
      className="hd-control hd-slider"
      role="group"
      aria-label={t('Language', 'Idioma')}
      data-second={language === languages[1]?.id || undefined}
    >
      <span className="hd-thumb" aria-hidden="true" />
      {languages.map((entry) => (
        <Link
          key={entry.id}
          to={pathIn(entry, pathname)}
          hrefLang={entry.tag}
          lang={entry.tag}
          aria-label={`${entry.name} (${entry.tag.slice(0, 2).toUpperCase()})`}
          aria-current={entry.id === language ? 'true' : undefined}
        >
          {entry.tag.slice(0, 2).toUpperCase()}
        </Link>
      ))}
    </div>
  )
}

function ThemeToggle() {
  const { copy } = useLanguage()
  return (
    <button
      type="button"
      className="hd-control hd-slider hd-theme theme-toggle"
      onClick={switchTheme}
      aria-label={copy.nav.theme}
      title={copy.nav.theme}
    >
      <span className="hd-thumb" aria-hidden="true" />
      <span>
        <Phosphor name="sun" />
      </span>
      <span>
        <Phosphor name="moon" />
      </span>
    </button>
  )
}

/** An entry of the menu; a phone shows the short form of its name. The one that is our `own` tool stands apart. */
export type Entry = { to: string; label: string; short?: string; own?: boolean }

/** Our own tool on the site that it has for itself. */
export type Outside = { href: string; label: string }

function Way({ to, label, short, own }: Entry) {
  const { path } = useLanguage()
  return (
    <NavLink className={own ? 'hd-control own-link' : 'nav-link'} to={path(to)} viewTransition>
      {own && <ProgramMark />}
      {short ? (
        <>
          <span className="nav-long">{label}</span>
          <span className="nav-short">{short}</span>
        </>
      ) : (
        label
      )}
    </NavLink>
  )
}

/**
 * The name leads home, the menu names the parts of the site, and the controls end with our own tool.
 * A page about another tool of ours puts that one there, with `outside`.
 */
export function Header({ links, outside }: { links: Entry[]; outside?: Outside }) {
  const { copy, path } = useLanguage()
  const ways = (own: boolean) =>
    links.filter((link) => Boolean(link.own) === own).map((link) => <Way key={link.to} {...link} />)
  return (
    <header className="site-header">
      <div className="site-header-inner">
        <Link className="brand" to={path('/')} viewTransition>
          <Word />
        </Link>
        <nav className="site-nav" aria-label={copy.nav.menu}>
          {ways(false)}
        </nav>
        <div className="site-tools">
          <Languages />
          <ThemeToggle />
          <a
            className="hd-control hd-round code-link"
            href={first?.repository}
            aria-label={copy.nav.code}
            title={copy.nav.code}
          >
            <Phosphor name="github-logo" />
          </a>
          {outside ? (
            <a className="hd-control own-link" href={outside.href}>
              {outside.label}
              <Phosphor name="arrow-right" />
            </a>
          ) : (
            ways(true)
          )}
        </div>
      </div>
    </header>
  )
}
