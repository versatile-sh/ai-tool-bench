import { Link } from 'react-router'
import { int } from '../../../src/format.ts'
import { State } from '../../kit/index.tsx'
import { Fold } from '../../kit/motion.tsx'
import { OwnRule } from '../score/own-rule.tsx'
import { share } from '../score/words.ts'
import { useLanguage } from '../use-language.ts'
import type { Whole } from './data.server.ts'
import { WholeGains, WholeMoments } from './gains.tsx'
import { WholeMoney, WholeSize } from './money.tsx'
import { WholeStart } from './start.tsx'
import { Coded } from '../select/line.tsx'
import { BESIDE, ENDINGS, MOVED, NOT_IN, TITLES, WAS_ON } from './words.ts'
import './whole.css'

type Language = ReturnType<typeof useLanguage>

const saidOf = ({ change, moved }: Whole['price'], { language }: Language): string =>
  moved === 'open' ? MOVED.open[language] : `${share(language, change)} ${MOVED[moved][language]}`

function rightOf({ right: [without, own] }: Whole, { t, language }: Language): string {
  const count = (value: number) => int(language, value)
  return t(
    `Right jobs: ${count(own.passed)} of ${count(own.total)}, against ${count(without.passed)} of ${count(without.total)} without it.`,
    `Tarefas certas: ${count(own.passed)} de ${count(own.total)}, contra ${count(without.passed)} de ${count(without.total)} sem ele.`,
  )
}

/** Where most of the saving comes from, in one sentence; how it was estimated stands in the details. */
function Source({ of: { money } }: { of: Whole }) {
  const { t, language } = useLanguage()
  if (!money?.start) return null
  const [part, saved] = [money.start.saved, money.all.saved].map((cents) => int(language, Math.round(cents)))
  return (
    <p>
      {t(
        `By our estimate, about ${part} of the ${saved} cents saved come from the smaller start, which stays off by default.`,
        `Pela nossa estimativa, uns ${part} dos ${saved} centavos economizados vêm do início menor, que fica desligado por padrão.`,
      )}
    </p>
  )
}

/** What is not in the number, so that nobody expects it there. */
function Limits({ of: { id } }: { of: Whole }) {
  const { language } = useLanguage()
  const missing = NOT_IN[id]?.[language]
  return missing ? (
    <p className="whole-note">
      <Coded>{missing}</Coded>
    </p>
  ) : null
}

/** Everything else about one test, closed until somebody asks for it. */
function Details({ of }: { of: Whole }) {
  const words = useLanguage()
  const { t, language, path } = words
  const { soon, jobs, projects, href, money } = of
  const count = (value: number) => int(language, value)
  return (
    <Fold title={t('Details: jobs, parts and method', 'Detalhes: tarefas, partes e método')}>
      <div className="whole-more">
        <p>
          <WholeSize of={of} />
        </p>
        <WholeStart of={of.startAlone} />
        {soon && (
          <p>
            {t(
              'Price less than an hour after another session',
              'Preço menos de uma hora depois de outra sessão',
            )}
            : {saidOf(soon, words)}.
          </p>
        )}
        {money?.kinds.length ? (
          <WholeMoney of={of} />
        ) : (
          <p>
            <Coded>{WAS_ON[of.id][language]}</Coded>
          </p>
        )}
        <p>
          {t(
            `One recording: ${count(jobs)} short jobs in ${count(projects)} projects in Go, with one model. The map of the code was made before the clock started, and its time is not in the numbers.`,
            `Uma gravação: ${count(jobs)} tarefas curtas em ${count(projects)} projetos em Go, com um modelo. O mapa do código foi feito antes de o relógio começar, e o tempo dele não está nos números.`,
          )}{' '}
          <Link to={path(href)} viewTransition>
            {t('Open the test', 'Abrir o teste')}
          </Link>
        </p>
      </div>
    </Fold>
  )
}

/** A test that has not the main place: its number with its verdict and its right jobs. */
function Beside({ of }: { of: Whole }) {
  const words = useLanguage()
  const { language } = words
  const { tone, says } = ENDINGS[of.ending]
  return (
    <section className="whole-beside" aria-label={BESIDE[of.id][language]}>
      <h3>
        {BESIDE[of.id][language]}: <strong>{saidOf(of.price, words)}</strong>
      </h3>
      <p>
        <State is={tone}>{says[language]}</State>
      </p>
      <p>
        {rightOf(of, words)} {of.strict && <OwnRule />}
      </p>
      <Source of={of} />
      <Details of={of} />
    </section>
  )
}

/** The price of the same jobs without our program and with it, whichever way it went: the facts first, the rest closed. */
export function WholeRow({ of: [main, ...others] }: { of: Whole[] }) {
  const words = useLanguage()
  const { language } = words
  if (!main) return null
  const { tone, says } = ENDINGS[main.ending]
  return (
    <section className="whole k-card" aria-labelledby="whole">
      <h2 id="whole">{TITLES[main.id][language]}</h2>
      <p>
        <State is={tone}>{says[language]}</State>
      </p>
      <WholeMoments of={main} tone={tone} />
      <Source of={main} />
      <p>
        {rightOf(main, words)} {main.strict && <OwnRule />}
      </p>
      <WholeGains of={main} />
      <Limits of={main} />
      <Details of={main} />
      {others.map((one) => (
        <Beside key={one.id} of={one} />
      ))}
    </section>
  )
}
