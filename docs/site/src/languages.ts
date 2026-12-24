/** The languages of the site. The first one stands at the root; every other one under its prefix. */
export const languages = [
  { id: 'en', prefix: '', tag: 'en', locale: 'en_US', name: 'English' },
  { id: 'pt-br', prefix: '/pt-br', tag: 'pt-BR', locale: 'pt_BR', name: 'Português' },
] as const

export type Language = (typeof languages)[number]
export type LanguageId = Language['id']

const under = (path: string, prefix: string) =>
  path === prefix || path.startsWith(`${prefix}/`) || path.startsWith(`${prefix}#`)

export function languageOf(path: string): Language {
  return languages.find(({ prefix }) => prefix && under(path, prefix)) ?? languages[0]
}

export function plainPath(path: string): string {
  const plain = path.slice(languageOf(path).prefix.length)
  return plain.startsWith('/') ? plain : `/${plain}`
}

export function pathIn({ prefix }: { prefix: string }, path: string): string {
  const plain = plainPath(path)
  return prefix && /^\/(#|$)/.test(plain) ? `${prefix}${plain.slice(1)}` : `${prefix}${plain}`
}

export const localize = (language: LanguageId, path: string): string =>
  pathIn(languages.find((l) => l.id === language) ?? languages[0], path)
