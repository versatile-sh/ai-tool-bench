import { data, type MetaDescriptor } from 'react-router'
import { languageOf } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { findings, races } from '../components/vxc/data.server.ts'
import { Vxc } from '../components/vxc/vxc.tsx'
import type { Route } from './+types/vxc'

/** One task of the comparison. The address without a task opens the first one; an unknown task is not a page. */
export function loader({ params }: Route.LoaderArgs) {
  const all = races()
  const race = params.task ? all.slice(1).find(({ id }) => id === params.task) : all[0]
  if (!race) throw data(null, { status: 404 })
  return { race, tasks: all.map(({ id }) => id), findings: findings() }
}

/** Title and description in the language of the address. */
export const meta = ({ location }: Route.MetaArgs): MetaDescriptor[] =>
  languageOf(location.pathname).id === 'en'
    ? pageMeta(
        location.pathname,
        'vxc against golangci-lint',
        'Two linters for Go check the same public repositories. How long each one takes, how much memory it needs and whether both find the same.',
      )
    : pageMeta(
        location.pathname,
        'vxc contra golangci-lint',
        'Dois linters de Go checam os mesmos repositórios públicos. Quanto cada um demora, quanta memória usa e se os dois acham o mesmo.',
      )

export default function VxcPage({ loaderData }: Route.ComponentProps) {
  return <Vxc {...loaderData} />
}
