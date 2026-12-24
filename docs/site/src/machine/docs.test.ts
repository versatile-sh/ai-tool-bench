import { afterAll, beforeAll, describe, expect, test } from 'bun:test'
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { documents } from './docs.server.ts'
import { fileAt } from './files.server.ts'
import { llms } from './llms.server.ts'

const METHOD = `# The \`method\`

One. [Time](TIME.md#parts) says more about the clocks of a session.

<!-- table: times -->
| Part | Proof |
|---|---|
| Sum | [\`Phases\`](../internal/session/phases.go "a \\"quoted\\" title") and [all results](../results) |

\`<!-- kept in code -->\` and [a site](https://example.com/a) and [here](#proof)

\`\`\`html
<!-- kept in a block -->
\`\`\`
`

const method = (): string => fileAt('/docs/METHOD.md')?.body ?? ''

describe('the documents of the method', () => {
  const root = mkdtempSync(join(tmpdir(), 'bench-docs-'))
  const before = process.env['BENCH_DATA']

  beforeAll(() => {
    mkdirSync(join(root, 'docs'))
    writeFileSync(join(root, 'docs/METHOD.md'), METHOD)
    writeFileSync(
      join(root, 'docs/TIME.md'),
      '# Time\n\nFour parts that add up to the whole length of a session.\n',
    )
    writeFileSync(join(root, 'docs/INDEPENDENT.md'), '# Numbers of other people\n\nText.\n')
    writeFileSync(join(root, 'docs/OLD.md'), '# Old\n\nSee [the others](INDEPENDENT.md).\n')
    process.env['BENCH_DATA'] = root
  })

  afterAll(() => {
    if (before === undefined) delete process.env['BENCH_DATA']
    else process.env['BENCH_DATA'] = before
    rmSync(root, { recursive: true })
  })

  test('are served at their own address, as Markdown', () => {
    expect(fileAt('/docs/METHOD.md')?.type).toStartWith('text/markdown')
    expect(fileAt('/docs/NOTHING.md')).toBeUndefined()
    expect(fileAt('/docs/../package.json')).toBeUndefined()
  })

  test('never include measurements of other people, or a document that points at them', () => {
    expect(documents().map(({ name }) => name)).toEqual(['METHOD.md', 'TIME.md'])
    expect(fileAt('/docs/INDEPENDENT.md')).toBeUndefined()
    expect(fileAt('/docs/OLD.md')).toBeUndefined()
  })

  test('link to each other here, and to every other file in the repository', () => {
    expect(method()).toContain('[Time](TIME.md#parts)')
    expect(method()).toMatch(
      /\[`Phases`\]\(https:\/\/github\.com\/[^)]+\/internal\/session\/phases\.go "a \\"quoted\\" title"\)/,
    )
    expect(method()).toMatch(/\[all results\]\(https:\/\/github\.com\/[^)]+\/results\)/)
    expect(method()).toContain('[a site](https://example.com/a) and [here](#proof)')
  })

  test('lose the notes for programs, and nothing inside code', () => {
    expect(method()).not.toContain('table: times')
    expect(method()).toContain('`<!-- kept in code -->`')
    expect(method()).toContain('```html\n<!-- kept in a block -->\n```')
  })

  test('stand in the map for AIs with their title and what they answer', () => {
    expect(llms('en')).toContain(
      '[The method](https://bench.versatile.sh/docs/METHOD.md): One. Time says more about the clocks of a session.',
    )
    expect(llms('pt-br')).toContain('## O método completo, em inglês')
  })
})
