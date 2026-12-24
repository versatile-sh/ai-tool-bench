import { Link } from 'react-router'
import { PROGRAM, PROGRAM_PAGE } from '../../src/data/program.ts'
import { suites } from '../../src/suites.ts'
import { AROUND, VERSATILE } from '../../src/word.ts'
import { Phosphor } from '../kit/phosphor.tsx'
import { vars } from '../kit/vars.ts'
import { useLanguage } from './use-language.ts'

const [first] = suites

/** Draws the name once, when it comes into view, and then lets go of it, so that its edges stay sharp; with reduced motion it simply stands there. */
function draw(node: HTMLDivElement | null) {
  if (!node || matchMedia('(prefers-reduced-motion: reduce)').matches) return undefined
  const rest = () => {
    const moving = node.getAnimations({ subtree: true }).some(({ playState }) => playState !== 'finished')
    if (!moving) delete node.dataset.state
  }
  const observer = new IntersectionObserver(
    ([entry]) => {
      if (!entry?.isIntersecting) return
      node.dataset.state = 'drawn'
      observer.disconnect()
    },
    { threshold: 0.35 },
  )
  node.dataset.state = 'armed'
  node.addEventListener('animationend', rest)
  observer.observe(node)
  return () => {
    observer.disconnect()
    node.removeEventListener('animationend', rest)
  }
}

type Letter = { shape: string; word: 'around' | 'versatile'; place: string }

const around = AROUND.map(([x, shape]): Letter => ({ shape, word: 'around', place: `translate(${x} 0)` }))

/** Every letter of the name in its order, all on one base line, with the sizes and gaps of the phrase on the first page. */
const NAME: Letter[] = [
  ...around.slice(0, 1),
  ...VERSATILE.map((shape): Letter => ({
    shape,
    word: 'versatile',
    place: 'translate(-167.2 -1791.8) scale(11.818)',
  })),
  ...around.slice(1),
]

/** "a versatile benchmark" as wide as the page, drawn letter by letter as vxc.versatile.sh draws its own name. */
const DrawnName = () => (
  <div ref={draw} className="foot-name" aria-hidden="true">
    <svg viewBox="46 -1233 11502 1246">
      {NAME.map(({ shape, word, place }, index) => {
        const id = `foot-letter-${index}`
        return (
          <g key={id} className={`foot-${word}`} transform={place} style={vars({ '--letter': index })}>
            <defs>
              <path id={id} d={shape} pathLength={1} />
            </defs>
            <use href={`#${id}`} className="foot-ink" />
            <use href={`#${id}`} className="foot-trace" />
          </g>
        )
      })}
    </svg>
  </div>
)

type Way = { to: string; label: string; plain?: boolean }

function Column({ title, ways }: { title: string; ways: Way[] }) {
  return (
    <nav aria-label={title}>
      <p>{title}</p>
      <ul>
        {ways.map(({ to, label, plain }) => (
          <li key={label}>{plain ? <a href={to}>{label}</a> : <Link to={to}>{label}</Link>}</li>
        ))}
      </ul>
    </nav>
  )
}

/** Who made it, everything the site holds, and its whole name drawing itself. */
export function Footer() {
  const { copy, t, path } = useLanguage()
  const code = first?.repository
  return (
    <footer className="site-footer">
      <div className="foot-columns">
        <div className="foot-maker">
          <p>
            {t('Made by', 'Feito pela')} <a href="https://versatile.sh">versatile.sh</a>
          </p>
          <a className="hd-control hd-round" href={code} aria-label={copy.nav.code} title={copy.nav.code}>
            <Phosphor name="github-logo" />
          </a>
        </div>
        <Column
          title={t('Results', 'Resultados')}
          ways={[
            { to: path('/ai'), label: t('AI tools', 'Ferramentas de IA') },
            { to: path('/skills'), label: t('AI skills', 'Skills de IA') },
            { to: path('/vxc'), label: 'VXC' },
            { to: path('/best'), label: t('Best for each job', 'Melhor para cada tarefa') },
          ]}
        />
        <Column
          title={PROGRAM}
          ways={[
            { to: path(PROGRAM_PAGE), label: t(`Use ${PROGRAM}`, `Usar o ${PROGRAM}`) },
            { to: path('/best'), label: t('What it calls and why', 'O que ele chama e por quê') },
          ]}
        />
        <Column
          title={t('Method', 'Método')}
          ways={[
            { to: path('/how'), label: t('How we test', 'Como testamos') },
            { to: path('/llms.txt'), label: t('For your AI', 'Para a sua IA'), plain: true },
            {
              to: '/data/v1/index.json',
              label: t('All data as JSON', 'Todos os dados em JSON'),
              plain: true,
            },
          ]}
        />
        <Column
          title={t('Project', 'Projeto')}
          ways={[
            { to: code ?? '', label: 'GitHub', plain: true },
            { to: `${code}/blob/main/CONTRIBUTING.md`, label: t('Contribute', 'Contribuir'), plain: true },
            { to: `${code}/blob/main/LICENSE`, label: t('License', 'Licença'), plain: true },
          ]}
        />
      </div>
      <DrawnName />
    </footer>
  )
}
