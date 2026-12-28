import type { Source } from '../../../src/data/select.ts'
import { Panes, type Pane } from '../panes.tsx'
import { useHash } from '../use-hash.ts'
import { useLanguage } from '../use-language.ts'
import { Calls } from './calls.tsx'
import type { Select } from './data.server.ts'
import { Demo } from './demo.tsx'
import { Steps } from './how.tsx'
import { Install } from './install.tsx'
import { Questions } from './questions.tsx'
import { CARD, PARTS, partPath, PLACES_BEFORE, type PartId } from './words.ts'

/** What our own program is, in four parts of one card, each with an address of its own. */
export function PartsCard({ part, repository, released, ...select }: { part?: PartId } & Source & Select) {
  const { t, path } = useLanguage()
  const place = useHash()
  const parts: Record<PartId, Pick<Pane, 'drawing' | 'name' | 'short' | 'count' | 'shows'>> = {
    how: {
      drawing: 'swap',
      name: t('How it works', 'Como funciona'),
      short: t('How', 'Como'),
      shows: (
        <>
          <Demo examples={select.examples} pasted={select.pasted} />
          <Steps />
        </>
      ),
    },
    calls: {
      drawing: 'list-checks',
      name: t('What it calls', 'O que ele chama'),
      short: t('Calls', 'Chamadas'),
      count: select.counts.on,
      shows: <Calls {...select} />,
    },
    install: {
      drawing: 'download-simple',
      name: t('Install', 'Instalar'),
      shows: <Install repository={repository} released={released} />,
    },
    questions: {
      drawing: 'chat-dots',
      name: t('Questions', 'Perguntas'),
      shows: <Questions />,
    },
  }
  return (
    <Panes
      id={CARD}
      label={t('About it', 'Sobre ele')}
      open={part ?? PLACES_BEFORE[place] ?? PARTS[0]}
      panes={PARTS.map((id) => Object.assign({ id, to: path(partPath(id)) }, parts[id]))}
    />
  )
}
