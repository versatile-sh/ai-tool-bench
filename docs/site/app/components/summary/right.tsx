import type { Pass } from '../../../src/data/model.ts'
import { int } from '../../../src/format.ts'
import { useLanguage } from '../use-language.ts'
import { Roll, type RollClay } from '../roll.tsx'
import { Tested } from '../score/tested.tsx'
import type { Remembered } from './data.server.ts'
import { Tile } from './tile.tsx'
import { CLAY } from './ways.ts'
import { eachWords, movedWords, signed } from './words.ts'

function Passed({ of: { passed, total }, says, clay }: { of: Pass; says: string; clay: RollClay }) {
  const { t, language } = useLanguage()
  const count = `${int(language, passed)} ${t('of', 'de')} ${int(language, total)}`
  return (
    <p className="yr-count">
      <Roll share={passed / total} clay={clay} />
      <span>
        <b>{count}</b> {says}
      </span>
    </p>
  )
}

function Test({ test, tool }: { test: Remembered; tool: string }) {
  const { t, language, path } = useLanguage()
  const right = t('right', 'certas')
  return (
    <div className="y-ways">
      <div className="y-note">
        <h3>
          <a href={path(test.href)}>{test.name[language]}</a>
        </h3>
        <span>{test.says[language]}</span>
        <Tested score={test} />
      </div>
      <ul className="y-list">
        {test.ways.map(({ arm, role, name, checked, right: passed, each, change }) => (
          <li key={arm} className="y-row yr-row">
            <div className="y-name">
              <Tile role={role} tool={tool} />
              <div>
                <b>{name[language]}</b>
              </div>
            </div>
            <div className="y-look">
              {checked && (
                <Passed
                  of={checked}
                  says={t('pass our hidden check', 'passam na conferência')}
                  clay={CLAY[role]}
                />
              )}
              <Passed
                of={passed}
                clay={CLAY[role]}
                says={checked ? t('when readers agree, too', 'com o sim dos leitores') : right}
              />
            </div>
            <p className="y-figure">
              <small>
                {eachWords(language, each)}
                {change !== undefined && (
                  <span>
                    {signed(language, change).slice(1)} {movedWords(language, true, change)}
                  </span>
                )}
              </small>
            </p>
          </li>
        ))}
      </ul>
    </div>
  )
}

/** For a tool that is there to remember: how many jobs come out right on each side, and small beside it the price. */
export function RightJobs({ tests, tool }: { tests: Remembered[]; tool: string }) {
  const { t } = useLanguage()
  return (
    <section className="y-block k-card" aria-labelledby="y-right">
      <h2 id="y-right">{t('How many jobs come out right', 'Quantas tarefas saem certas')}</h2>
      <p className="y-note">
        {t(
          'A longer bar is better. The price is in small type.',
          'Barra mais longa é melhor. O preço está em letra pequena.',
        )}
      </p>
      {tests.map((test) => (
        <Test key={test.id} test={test} tool={tool} />
      ))}
    </section>
  )
}
