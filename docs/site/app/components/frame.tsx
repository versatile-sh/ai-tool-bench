import { Link } from 'react-router'
import { languages, pathIn } from '../../src/languages.ts'
import { suites } from '../../src/suites.ts'
import { SiteHeader } from '../kit/header.tsx'
import { Word } from './logo.tsx'
import { useLanguage } from './use-language.ts'

const [first] = suites

/** An entry of the menu. The one that is our `own` tool stands apart, as the main action. */
export type Entry = { to: string; label: string; own?: boolean }

/** Our own tool on the site that it has for itself. */
export type Outside = { href: string; label: string }

/**
 * The name leads home, the menu names the parts of the site, and the controls end with our own tool.
 * A page about another tool of ours puts that one there, with `outside`.
 */
export function Header({ links, outside }: { links: Entry[]; outside?: Outside }) {
  const { copy, t, path, pathname, language } = useLanguage()
  const own = links.find((link) => link.own)
  const ways = links
    .filter((link) => !link.own)
    .map(({ to, label }) => {
      const href = path(to)
      return { href, label, current: pathname === href || pathname.startsWith(`${href}/`) }
    })
  const tongues = languages.map((entry) => ({
    href: pathIn(entry, pathname),
    tag: entry.tag,
    name: entry.name,
    short: entry.tag.slice(0, 2).toUpperCase(),
    current: entry.id === language,
  }))
  return (
    <SiteHeader
      brand={
        <Link className="k-brand" to={path('/')} viewTransition>
          <Word />
        </Link>
      }
      ways={ways}
      words={{
        menu: copy.nav.menu,
        close: t('Close', 'Fechar'),
        theme: copy.nav.theme,
        language: t('Language', 'Idioma'),
        code: copy.nav.code,
      }}
      tongues={tongues}
      code={first?.repository}
      action={outside ?? (own && { href: path(own.to), label: own.label })}
    />
  )
}
