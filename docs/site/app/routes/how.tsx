import { data, type MetaDescriptor } from 'react-router'
import { languageOf } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { Evals } from '../components/how/evals.tsx'
import { Fair } from '../components/how/fair.tsx'
import { howData } from '../components/how/how.server.ts'
import { IdeaTab } from '../components/how/idea.tsx'
import { Numbers } from '../components/how/numbers.tsx'
import { Proof } from '../components/how/proof.tsx'
import { isTab } from '../components/how/tabs.ts'
import { ProgramCall } from '../components/select/call.tsx'
import { useLanguage } from '../components/use-language.ts'
import { PageHead } from '../figures/page.tsx'
import { Tabs } from '../figures/tabs.tsx'
import { Underlined } from '../kit/marks.tsx'
import '../styles/how.css'
import type { Route } from './+types/how'

/** The data of one tab. The address without a tab opens the first one; an unknown name is not a page. */
export function loader({ params }: Route.LoaderArgs) {
  const tab = params.tab ?? 'idea'
  const found = isTab(tab) ? howData(tab, params.eval) : undefined
  if (!found) throw data(null, { status: 404 })
  return found
}

/** Title and description in the language of the address. */
export const meta = ({ location }: Route.MetaArgs): MetaDescriptor[] =>
  languageOf(location.pathname).id === 'en'
    ? pageMeta(
        location.pathname,
        'How we test',
        'We run every test ourselves: the same job without and with the tool, and we check the results. How it runs, what keeps it fair and how to run it again.',
      )
    : pageMeta(
        location.pathname,
        'Como testamos',
        'Nós mesmos fazemos todos os testes: a mesma tarefa sem e com a ferramenta, e conferimos os resultados. Como roda, por que é justo e como rodar de novo.',
      )

function Content({ found }: { found: Route.ComponentProps['loaderData'] }) {
  if (found.tab === 'idea') return <IdeaTab plan={found.plan} />
  if (found.tab === 'evals') return <Evals data={found.evals} />
  if (found.tab === 'fair') return <Fair data={found.fair} />
  if (found.tab === 'numbers') return <Numbers data={found.numbers} />
  return <Proof data={found.proof} />
}

/** The name of a tab, and the one word that a phone has room for. */
const TabName = ({ name, word }: { name: string; word: string }) => (
  <>
    <span className="how-name">{name}</span>
    <span className="how-word">{word}</span>
  </>
)

/** How a result is made, in five tabs that each fit one screen. */
export default function How({ loaderData }: Route.ComponentProps) {
  const { t, path } = useLanguage()
  const items = [
    {
      to: path('/how'),
      label: <TabName name={t('The idea', 'A ideia')} word={t('Idea', 'Ideia')} />,
      end: true,
    },
    {
      to: path('/how/evals'),
      label: <TabName name={t('The evals', 'Os evals')} word="Evals" />,
    },
    {
      to: path('/how/fair'),
      label: <TabName name={t('What keeps it fair', 'Por que é justo')} word={t('Fair', 'Justo')} />,
    },
    {
      to: path('/how/numbers'),
      label: <TabName name={t('The numbers', 'Os números')} word={t('Numbers', 'Números')} />,
    },
    {
      to: path('/how/proof'),
      label: <TabName name={t('The proof', 'As provas')} word={t('Proof', 'Provas')} />,
    },
  ]
  return (
    <div className="k-page p-cards how">
      <PageHead
        name={
          <>
            {t('How we ', 'Como ')}
            <Underlined>{t('test', 'testamos')}</Underlined>
          </>
        }
        say={t('We run every test ourselves.', 'Nós mesmos fazemos todos os testes.')}
      >
        <a href={loaderData.method}>{t('The full method', 'O método completo')}</a>
      </PageHead>
      <Tabs items={items} label={t('How we test', 'Como testamos')} />
      <div className="how-body" key={loaderData.tab}>
        <Content found={loaderData} />
      </div>
      <ProgramCall />
    </div>
  )
}
