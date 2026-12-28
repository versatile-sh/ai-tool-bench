import { index, route, type RouteConfig } from '@react-router/dev/routes'
import { PROGRAM_ID, PROGRAM_PAGES_BEFORE } from '../src/data/program.ts'
import { languages, type Language } from '../src/languages.ts'

const pagesIn = ({ id }: Language) => [
  index('routes/home.tsx', { id: `home-${id}` }),
  ...['llms.txt', 'llms-full.txt'].map((name) => route(name, 'routes/machine.ts', { id: `${name}-${id}` })),
  route('best/:group?', 'routes/best.tsx', { id: `best-${id}` }),
  route('how/:tab?/:eval?', 'routes/how.tsx', { id: `how-${id}` }),
  route('skills/:person?/:skill?', 'routes/skills.tsx', { id: `skills-${id}` }),
  route(`${PROGRAM_ID}/:part?`, 'routes/select.tsx', { id: `select-${id}` }),
  ...PROGRAM_PAGES_BEFORE.map((old) => route(old.slice(1), 'routes/moved.ts', { id: `moved${old}-${id}` })),
  route('vxc/:task?', 'routes/vxc.tsx', { id: `vxc-${id}` }),
  route(':suite', 'routes/suite.tsx', { id: `suite-${id}` }),
  ...['people', 'go', 'vxc'].map((old) =>
    route(`ai/${old}`, 'routes/moved.ts', { id: `moved-${old}-${id}` }),
  ),
  ...['files', 'search', 'changes', 'memory'].map((kind) =>
    route(`:suite/${kind}`, 'routes/suite.tsx', { id: `suite-${kind}-${id}` }),
  ),
  route(':suite/:tool', 'routes/tool.tsx', { id: `tool-${id}` }, [
    index('routes/tool.summary.tsx', { id: `tool-summary-${id}` }),
    route('tests/:test?', 'routes/tool.tests.tsx', { id: `tool-tests-${id}` }),
    route('quality', 'routes/tool.quality.tsx', { id: `tool-quality-${id}` }),
    route('numbers', 'routes/tool.numbers.tsx', { id: `tool-numbers-${id}` }),
    route('proof/:test?', 'routes/tool.proof.tsx', { id: `tool-proof-${id}` }),
  ]),
  route(':suite/:tool/:case', 'routes/case.tsx', { id: `case-${id}` }),
  route(':suite/:tool/:case/:item', 'routes/item.tsx', { id: `item-${id}` }),
  route(':suite/:tool/:case/:item/lines/:arm', 'routes/lines.ts', { id: `lines-${id}` }),
  route(':suite/:tool/:case/:item/raw/:arm', 'routes/raw.ts', { id: `raw-${id}` }),
  route(':suite/:tool/:case/:item/pair/:arm', 'routes/pair.ts', { id: `pair-${id}` }),
]

const files = [
  'robots.txt',
  'sitemap.xml',
  'docs/:file',
  ...['index.json', 'best.json', 'schema.json', 'tools/:file', 'tests/:tool/:file', 'skills/:file'].map(
    (path) => `data/v1/${path}`,
  ),
].map((path) => route(path, 'routes/machine.ts', { id: path }))

export default files.concat(
  languages.flatMap((language) =>
    language.prefix
      ? [route(language.prefix.slice(1), `routes/${language.id}.tsx`, pagesIn(language))]
      : pagesIn(language),
  ),
) satisfies RouteConfig
