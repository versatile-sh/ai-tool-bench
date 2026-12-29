import type { Words } from '../../../src/data/status.ts'
import type { Verdict } from './verdicts.server.ts'

/** What the test of a web page in three forms counted, as its result and its recording hold it. */
export const WEB_PAGE = {
  test: 'work-web-page',
  day: '2026-12-28',
  pages: 27,
  together: -42.1,
  typical: -40.4,
  right: { with: 131, without: 131, of: 131 },
  network: { markdown: 15, ours: 3, html: 1, of: 135 },
  saved: { forms: 16, html: 48, ours: 46, markdown: 20, of: 48 },
}

const HREF = `/ai/flavors/tests/${WEB_PAGE.test}`

const size = (change: number): number => Math.round(Math.abs(change))

/** The saving of a typical job, as both pages say it. */
export const WEB_PAGE_BADGE: Words = {
  en: `${size(WEB_PAGE.typical)}% cheaper`,
  'pt-br': `${size(WEB_PAGE.typical)}% mais barata`,
}

/** What the reader of the web page row has to know, in the order in which it is read. */
export const WEB_PAGE_SAID: Words[] = [
  {
    en: `Compared with the raw HTML of a page that a person pastes or saves: on ${WEB_PAGE.pages} pages, whole jobs cost ${size(WEB_PAGE.together)}% less together, a typical one ${size(WEB_PAGE.typical)}% less.`,
    'pt-br': `Comparado com o HTML cru de uma página que a pessoa cola ou salva: em ${WEB_PAGE.pages} páginas, as tarefas inteiras custaram juntas ${size(WEB_PAGE.together)}% menos, e uma tarefa típica ${size(WEB_PAGE.typical)}% menos.`,
  },
  {
    en: 'What it leaves out: the fields of forms, some link addresses, scripts, styles and most of the markup.',
    'pt-br':
      'O que ele deixa de fora: os campos dos formulários, alguns endereços de links, scripts, estilos e quase toda a marcação.',
  },
  {
    en: 'We tried a short form of our own: between it and html-to-markdown, no difference in price is proven. The next version of Setsuzoku, 0.3.0, offers it for a pasted page with form fields. It is measured only for pasted pages and not offered as a command yet.',
    'pt-br':
      'Testamos uma forma curta nossa: entre ela e o html-to-markdown, nenhuma diferença de preço está provada. A próxima versão do Setsuzoku, a 0.3.0, a oferece para uma página colada com campos de formulário. Ela foi medida só em páginas coladas e ainda não é oferecida como comando.',
  },
  {
    en: `The agent could use the internet and did, in ${WEB_PAGE.network.markdown} of ${WEB_PAGE.network.of} sessions with Markdown, ${WEB_PAGE.network.ours} with our form and ${WEB_PAGE.network.html} with HTML: with Markdown it fetched live pages.`,
    'pt-br': `O agente podia usar a internet e usou, em ${WEB_PAGE.network.markdown} de ${WEB_PAGE.network.of} sessões com Markdown, ${WEB_PAGE.network.ours} com a nossa forma e ${WEB_PAGE.network.html} com HTML: com Markdown ele buscou páginas ao vivo.`,
  },
  {
    en: `A later test cut the network and asked about ${WEB_PAGE.saved.forms} saved pages with form fields: from Markdown ${WEB_PAGE.saved.markdown} of ${WEB_PAGE.saved.of} answers were right, from our short form ${WEB_PAGE.saved.ours} and from HTML ${WEB_PAGE.saved.html}.`,
    'pt-br': `Um teste posterior cortou a rede e perguntou sobre ${WEB_PAGE.saved.forms} páginas salvas com campos de formulário: com Markdown ${WEB_PAGE.saved.markdown} de ${WEB_PAGE.saved.of} respostas estavam certas, com a nossa forma curta ${WEB_PAGE.saved.ours} e com HTML ${WEB_PAGE.saved.html}.`,
  },
  {
    en: 'Pages that Claude fetches by itself were not tested.',
    'pt-br': 'Páginas que o próprio Claude busca não foram testadas.',
  },
]

/** The call of html-to-markdown, told by the newer test of whole jobs; every other call stays as it is. */
export function webPageCall<Call extends Verdict>(call: Call): Call {
  if (call.tool !== 'html-to-markdown') return call
  return {
    ...call,
    badge: WEB_PAGE_BADGE,
    part: { of: 'price', is: 100 + WEB_PAGE.typical },
    said: WEB_PAGE_SAID,
    right: WEB_PAGE.right,
    test: { name: { en: 'Web page, three forms', 'pt-br': 'Página web, três formas' }, href: HREF },
  }
}

export { HREF as WEB_PAGE_HREF }
