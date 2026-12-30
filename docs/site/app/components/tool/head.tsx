import { Link } from 'react-router'
import { PageHead } from '../../figures/page.tsx'
import { Tabs } from '../../figures/tabs.tsx'
import { useLanguage } from '../use-language.ts'
import type { ToolHead } from './data.server.ts'

const SHOWN = 4

function Versions({ versions, newest }: Pick<ToolHead, 'versions' | 'newest'>) {
  const { t } = useLanguage()
  if (versions.length === 0) return null
  const rest = versions.length - SHOWN
  return (
    <p>
      {versions.length === 1
        ? t('Version tested', 'Versão testada')
        : t('Versions tested', 'Versões testadas')}
      {versions.slice(0, SHOWN).map((version) => (
        <span key={version}>
          {' '}
          <b>{version}</b>
          {version === newest && t(', the newest', ', a mais nova')}
        </span>
      ))}
      {rest > 0 && <span> {t(`and ${rest} older`, rest === 1 ? 'e mais 1' : `e mais ${rest}`)}</span>}
      {newest && !versions.includes(newest) && (
        <span>{t(`. The newest is ${newest}`, `. A mais nova é a ${newest}`)}</span>
      )}
    </p>
  )
}

/** Which version was tested, or that nobody can get the tested program yet. */
function Tested({ head }: { head: ToolHead }) {
  const { t, language } = useLanguage()
  if (head.unreleased === 'all')
    return (
      <span>{t('The tested program is not released yet.', 'O programa testado ainda não foi lançado.')}</span>
    )
  return (
    <>
      {head.release ? (
        <span>{head.release[language]}</span>
      ) : (
        <Versions versions={head.versions} newest={head.newest} />
      )}
      {head.unreleased && (
        <span>
          {t(
            'Some tests used a program that is not released yet.',
            'Alguns testes usaram um programa que ainda não foi lançado.',
          )}
        </span>
      )}
    </>
  )
}

/** The name of a tool, what it does, the versions that were tested and the tabs of its pages. */
export function ToolHeader({ head }: { head: ToolHead }) {
  const { t, language, path } = useLanguage()
  const home = path(`/${head.suite}/${head.tool}`)
  const tabs = [
    ...(head.summary ? [{ to: home, label: t('Summary', 'Resumo'), end: true }] : []),
    { to: `${home}/tests`, label: t('Tests', 'Testes'), count: head.tests.length },
    { to: `${home}/quality`, label: t('Quality', 'Qualidade') },
    { to: `${home}/numbers`, label: t('Numbers', 'Números') },
    { to: `${home}/proof`, label: t('Proof', 'Provas') },
  ]
  return (
    <>
      <PageHead
        back={
          <Link to={path(`/${head.suite}`)} viewTransition>
            {t('AI tools', 'Ferramentas de IA')}
          </Link>
        }
        name={head.name}
        say={head.what?.[language]}
      >
        <Tested head={head} />
        {head.url && <a href={head.url}>{t('Project page', 'Página do projeto')}</a>}
      </PageHead>
      {head.tests.length > 0 && <Tabs items={tabs} label={head.name} />}
    </>
  )
}
