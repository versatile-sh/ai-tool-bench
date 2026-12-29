import { Link } from 'react-router'
import { toolName } from '../../kit/tools.tsx'
import { Five } from '../five/five.tsx'
import type { Five as Strip } from '../five/numbers.ts'
import { useLanguage } from '../use-language.ts'
import type { Tool } from './data.server.ts'
import { Pusher } from './pusher.tsx'

/** What the bars and the colours of the cards above it mean, in the words that these cards need. */
function Key({ of: { cells } }: { of: Strip }) {
  const { t } = useLanguage()
  return (
    <ul className="lp-key" data-key="colours">
      <li data-is="without">{t('without', 'sem')}</li>
      <li data-is="own">{t('with', 'com')}</li>
      <li data-is="proven">{t('proven', 'provado')}</li>
      <li data-is="even">
        {cells.some(({ state }) => state === 'doubt')
          ? t('may be luck, or does not count yet', 'pode ser sorte, ou ainda não conta')
          : t('may be luck', 'pode ser sorte')}
      </li>
      {cells.some(({ state }) => state === 'held') && (
        <li data-is="held">{t('stays as good', 'continua tão bom')}</li>
      )}
    </ul>
  )
}

/** The tool in view beside the list: the person moves the needle to it and its numbers stand below. */
export function Seen({ of: shown, picked }: { of: Tool; picked: boolean }) {
  const { language, t, path } = useLanguage()
  const { tool, five, what, href } = shown
  return (
    <aside className="lp-seen k-card" aria-label={t('The chosen tool', 'A ferramenta escolhida')}>
      <Pusher of={shown} />
      {five && (
        <Five
          key={tool}
          of={five}
          name={toolName(tool)}
          said
          brief
          lead={
            picked
              ? what[language]
              : t(
                  'The best one so far. Point at another tool to see it.',
                  'A melhor até agora. Aponte outra ferramenta para ver.',
                )
          }
        />
      )}
      {five && <Key of={five} />}
      <Link className="lp-open" to={path(href)}>
        {t(`Open ${toolName(tool)}`, `Abrir ${toolName(tool)}`)}
      </Link>
    </aside>
  )
}
