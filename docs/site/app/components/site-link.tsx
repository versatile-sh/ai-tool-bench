import { Link, NavLink } from 'react-router'
import type { LinkProps } from '../kit/link.tsx'

const FILE = /\.[a-z]+(#.*)?$/

/** The link of the kit's parts: a router link, a plain load for a file, and the mark of the open page on a main button. */
export function SiteLink({ href, ...rest }: LinkProps & { 'data-kind'?: string }) {
  if (FILE.test(href)) return <a href={href} {...rest} />
  const Way = rest['data-kind'] === 'main' ? NavLink : Link
  return <Way {...rest} to={href} viewTransition />
}
