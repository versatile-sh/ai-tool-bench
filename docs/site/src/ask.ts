import { localize, type LanguageId } from './languages.ts'
import { markdownPath, PUBLIC } from './machine/address.ts'

/** One tool that a question is about, with its page. */
export type Asked = { name: string; page: string }

/** The question that a person gives to their own AI: about one tool, or about all of them. */
export function questionFor(language: LanguageId, about?: Asked): string {
  const address = `${PUBLIC}${localize(language, about ? markdownPath(about.page) : '/llms.txt')}`
  if (language === 'pt-br')
    return about
      ? `Leia ${address} e me diga se ${about.name} vale a pena para mim, e por quê.`
      : `Leia ${address} e me diga qual dessas ferramentas de IA vale a pena para mim, e por quê.`
  return about
    ? `Read ${address} and tell me whether ${about.name} is worth it for me, and why.`
    : `Read ${address} and tell me which of these AI tools is worth it for me, and why.`
}
