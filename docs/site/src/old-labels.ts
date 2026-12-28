/** Labels that hid what a test found. A page says the result, and how much was tested, in their place. */
const OLD = [
  /\bnot proven\b/i,
  /\bunproven\b/i,
  /\bno(?:ne)? proven\b/i,
  /\btoo few (?:\w+ )?to tell\b/i,
  /\bwaits? for a (?:last )?proof\b/i,
  /\bNo data\b/,
  /\bNo result yet\b/,
  /\bn[ãa]o (?:est[áa] )?(?:com)?provad[oa]s?\b/i,
  /\b(?:nenhuma|sem) (?:economia|diferença) (?:com)?provada\b/i,
  /\b(?:economia|ainda) sem prova\b/i,
  /\besperam? a (?:última )?prova\b/i,
  /\bpoucos casos\b/i,
  /\bSem dados\b/,
  /\bAinda (?:não há|sem) resultado\b/,
]

/** The first of those labels in a text for a reader. */
export function oldLabelIn(text: string): string | undefined {
  for (const label of OLD) {
    const [found] = label.exec(text) ?? []
    if (found) return found
  }
  return undefined
}

/** The pages of the method, which explain the technical words. */
export const explains = (page: string): boolean => /^(?:\/pt-br)?\/(?:how|docs)(?:[/#?]|$)/.test(page)
