type Node = {
  tag: string
  tone?: string
  told?: string
  key?: Node
  hidden: boolean
  closed: boolean
  words: string
  parent?: Node
}

/** More characters than this are a sentence and no number. */
const LONGEST = 60

const VOID = new Set([
  'br',
  'img',
  'input',
  'hr',
  'link',
  'meta',
  'wbr',
  'source',
  'path',
  'circle',
  'line',
  'rect',
])

/** Classes for words that only a screen reader gets, so they explain no colour to somebody who sees it. */
const UNSEEN = /\b(p-hidden|hf-hidden|visually-hidden|lp-sr)\b/

/** The parts of a page in which a reader looks for the reason of a number. */
const ROWS = new Set(['li', 'tr', 'section', 'article', 'figure', 'details', 'main', 'body'])

const LESS =
  /^[-−]\s?\d|\b(cheaper|shorter|less|fewer|faster|barat[oa]s?|menor(es)?|menos|curt[oa]s?|rápid[oa]s?)\b/i
const MORE = /^\+\s?\d|\b(more|longer|dearer|slower|mais (car|long|lent)[oa]s?|maior(es)?|a mais)\b/i

/**
 * Whether a change in per cent goes the other way than its colour: a red saving, a yellow one, or a green cost.
 * A count such as `4 fewer right` names its own loss.
 */
function clashes(tone: string, words: string): boolean {
  if (!/\d\s?%/.test(words)) return false
  const [less, more] = [LESS.test(words), MORE.test(words)]
  if (tone === 'bad') return less && !more
  if (tone === 'good') return more && !less
  return tone === 'even' && (less || more)
}

/** What stands beside a number as the reason of its colour: a loss, a count of right jobs, a range or a doubt. */
const REASON =
  /\bright\b|\bcert[ao]s?\b|\blo(st|ses|ss)\b|\bperd|\bsomem\b|\bmissing\b|\bleaves out\b|\bdeixa de fora\b|\bfaltam\b|\bcatch\b|ressalva|chance|acaso|counts for nothing|ainda não conta|too few|poucos|may make more mistakes|pode errar mais|cut in the middle|cortad[oa]s no meio|almost|quase|not (yet )?clear|no clear|clar[ao]\b|probably|provavelmente|not tested|sem teste|jobs fail|tarefas falham|% (to|a) [-−+]|no range|sem faixa/i

export type Bare = { tone: string; number: string; row: string }

/** Adds visible words to an element and to all that hold it. */
function say(to: Node, words: string): void {
  if (to.hidden) return
  for (let node: Node | undefined = to; node; node = node.parent) node.words += words
}

/** The words of the element that a table names as its description, so a reason above the table counts for each line of it. */
function toldAbove(row: Node, named: Map<string, Node>): string {
  let table = row.tag === 'tr' ? row.parent : undefined
  while (table && table.tag !== 'table') table = table.parent
  return named.get(table?.told ?? '')?.words ?? ''
}

/** What the key of a panel must say about yellow, so that it explains a yellow card of the same panel. */
const LUCK = /\b(luck|sorte)\b/i

/** The panel that holds an element, which is the only place where a key of the colours counts. */
function panelOf(node: Node | undefined): Node | undefined {
  let at = node
  while (at && at.tag !== 'aside') at = at.parent
  return at
}

/** Whether a yellow number stands in a card of a panel whose own key says in visible words what yellow means. */
const isKeyed = (row: Node | undefined, tone: string | undefined): boolean =>
  tone === 'even' && row?.tag === 'li' && LUCK.test(panelOf(row)?.key?.words ?? '')

const tidy = (text: string): string => text.replaceAll(/\s+/g, ' ').trim()

/**
 * The coloured numbers of a page that say another thing than their colour while nothing in their row says why.
 * A change of at most one per cent is yellow by its size alone. A closed part is not looked into: what one opened job
 * shows is explained by the line about colours on its page.
 */
export async function bareColoursIn(html: string): Promise<Bare[]> {
  const found: Node[] = []
  const named = new Map<string, Node>()
  let at: Node | undefined
  await new HTMLRewriter()
    .on('*', {
      element(element) {
        if (VOID.has(element.tagName)) return
        if (at) say(at, ' ')
        const hidden =
          at?.hidden === true ||
          UNSEEN.test(element.getAttribute('class') ?? '') ||
          (at?.closed === true && element.tagName !== 'summary') ||
          ['script', 'style', 'svg', 'template'].includes(element.tagName)
        const closed = element.tagName === 'details' && element.getAttribute('open') === null
        const node: Node = { tag: element.tagName, hidden, closed, words: '', parent: at }
        const tone = element.getAttribute('data-tone')
        if (tone) node.tone = tone
        const told = element.getAttribute('aria-describedby')
        if (told) node.told = told
        const id = element.getAttribute('id')
        if (id) named.set(id, node)
        const panel = element.getAttribute('data-key') === 'colours' ? panelOf(at) : undefined
        if (panel) panel.key = node
        if (element.canHaveContent) {
          at = node
          element.onEndTag(() => {
            at = node.parent
          })
        }
        if (tone && !hidden) found.push(node)
      },
      text({ text }) {
        if (at) say(at, text)
      },
    })
    .transform(new Response(html))
    .text()
  return found.flatMap((node) => {
    const number = tidy(node.words)
    const size = Number(/([\d.,]+)%/.exec(number)?.[1]?.replace(',', '.') ?? Infinity)
    if (number.length > LONGEST || !clashes(node.tone ?? '', number)) return []
    if ((node.tone === 'even' && size <= 1) || REASON.test(number)) return []
    let row = node.parent
    while (row?.parent && !ROWS.has(row.tag)) row = row.parent
    const said = tidy(row?.words ?? '')
    return REASON.test(said) || (row && REASON.test(toldAbove(row, named))) || isKeyed(row, node.tone)
      ? []
      : [{ tone: node.tone ?? '', number, row: said }]
  })
}
