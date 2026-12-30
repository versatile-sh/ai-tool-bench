import { data } from 'react-router'
import { languageOf, plainPath } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { suiteById } from '../../src/suites.ts'
import { inTest } from '../components/next/data.server.ts'
import { TestedNow } from '../components/next/next.tsx'
import { kindAt, TABS } from '../components/results/kinds.ts'
import { entries, waiting } from '../components/results/list.server.ts'
import { ToolPanel, WaitingPanel } from '../components/results/panel.tsx'
import { briefScoreOf } from '../components/score/data.server.ts'
import { useLanguage } from '../components/use-language.ts'
import { PageHead } from '../figures/page.tsx'
import { Tabs } from '../figures/tabs.tsx'
import '../styles/list.css'
import type { Route } from './+types/suite'

const inKind = (id: string) => (entry: { kind: string }) => entry.kind === id

/** The tools of one category, and how many every category has, with the ones that wait for a result. */
export function loader({ params, url }: Route.LoaderArgs) {
  if (!suiteById(params.suite)) throw data(null, { status: 404 })
  const kind = kindAt(plainPath(url.pathname)).id
  const all = entries()
  const open = waiting()
  return {
    kind,
    counts: Object.fromEntries(TABS.map(({ id }) => [id, [...all, ...open].filter(inKind(id)).length])),
    entries: all
      .filter(inKind(kind))
      .map((entry) => ({ entry, score: briefScoreOf(entry.test, entry.tool) })),
    waiting: open.filter(inKind(kind)),
    inTest: inTest(),
  }
}

/** Localized results page title. */
export const meta = ({ location }: Route.MetaArgs) => {
  const language = languageOf(location.pathname).id
  const name = kindAt(plainPath(location.pathname)).name[language]
  return language === 'en'
    ? pageMeta(
        location.pathname,
        `AI tools: ${name}`,
        'Quality, price, time and tokens with and without each tool.',
      )
    : pageMeta(
        location.pathname,
        `Ferramentas de IA: ${name}`,
        'Qualidade, preço, tempo e tokens com e sem cada ferramenta.',
      )
}

/** The results, one category at a time: a panel for each tool, with the same measures under each other. */
export default function Results({ loaderData }: Route.ComponentProps) {
  const { t, language, path } = useLanguage()
  return (
    <div className="k-page list">
      <PageHead
        name={t('AI tools', 'Ferramentas de IA')}
        say={t('The same work with and without each tool.', 'O mesmo trabalho com e sem cada ferramenta.')}
      />
      <Tabs
        label={t('Categories', 'Categorias')}
        items={TABS.map(({ id, path: to, name }) => ({
          to: path(to),
          label: name[language],
          count: loaderData.counts[id],
          end: true,
        }))}
      />
      {loaderData.entries.map(({ entry, score }) => (
        <ToolPanel key={entry.tool} entry={entry} score={score} />
      ))}
      {loaderData.waiting.map((entry) => (
        <WaitingPanel key={entry.tool} entry={entry} />
      ))}
      <TestedNow inTest={loaderData.inTest} />
    </div>
  )
}
