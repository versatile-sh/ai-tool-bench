import { data } from 'react-router'
import { copyOf } from '../../src/i18n/index.ts'
import { languageOf } from '../../src/languages.ts'
import { pageMeta } from '../../src/meta.ts'
import { toolItem } from '../components/tool/data.server.ts'
import { ItemHeader, ItemPanel } from '../components/tool/item.tsx'
import type { Route } from './+types/item'

export function loader({ params }: Route.LoaderArgs) {
  const item = toolItem(params.suite, params.tool, params.case, params.item)
  if (!item) throw data(null, { status: 404 })
  return item
}

export const meta = ({ location, params }: Route.MetaArgs) => {
  const { id } = languageOf(location.pathname)
  const words = copyOf[id]
  return pageMeta(location.pathname, words.meta.item(params.tool, params.item), words.home.lead)
}

export default function ItemPage({ loaderData }: Route.ComponentProps) {
  return (
    <div className="p-page t-page">
      <ItemHeader item={loaderData} />
      <ItemPanel item={loaderData} />
    </div>
  )
}
