import { describe, expect, test } from 'bun:test'
import { createElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { createRoutesStub } from 'react-router'
import type { OfTool } from '../components/select/data.server.ts'
import { toolHead } from '../components/tool/data.server.ts'
import ToolLayout from './tool.tsx'

/** A choice of its own: whether the benchmark has chosen yet depends on the data, and the frame does not. */
const ours: OfTool = {
  tool: 'rtk',
  counts: { all: 1, on: 1, waits: 0, asks: 0, off: 0 },
  typed: { on: [{ en: 'wc -l', 'pt-br': 'wc -l' }], waits: [], asks: [] },
  off: [],
  sessions: false,
  pasted: [],
}

/** The frame of a tool page around a tab whose own loader gave `tab`; returns how many calls the frame draws. */
function calls(tab: object | null): number {
  const head = { ...toolHead('ai', 'rtk')!, ours }
  const Page = createRoutesStub([
    {
      id: 'tool',
      path: '/ai/rtk',
      Component: ToolLayout,
      loader: () => head,
      children: [{ id: 'tab', index: true, Component: () => null, loader: () => tab }],
    },
  ])
  const hydrationData = { loaderData: { tool: head, tab } }
  const html = renderToStaticMarkup(createElement(Page, { initialEntries: ['/ai/rtk'], hydrationData }))
  return html.split('class="call k-card"').length - 1
}

describe('the frame of a tool page', () => {
  test('ends with the call to our program', () => {
    expect(calls(null)).toBe(1)
  })

  test('leaves it away under a Summary, which carries its own under the verdict', () => {
    expect(calls({ digest: {} })).toBe(0)
  })
})
