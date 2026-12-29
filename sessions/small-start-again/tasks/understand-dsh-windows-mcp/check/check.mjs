import assert from 'node:assert/strict'
import { REPO, reply, unchanged } from '/inputs/lib/helpers.mjs'

const says = (what, pattern) => assert.match(reply().replace(/\*/g, '').replace(/’/g, "'"), pattern, `nothing says ${what}`)

const { entryForVersion, latestStableEntry, latestStableVersion, parseIndex } = await import(`${REPO}/lib/pypi.js`)

const entries = parseIndex(`<a href="windows_mcp-0.8.10-py3-none-any.whl">a</a>
<a href="windows_mcp-0.8.11-py3-none-any.whl" data-yanked="broken">b</a>`, 'https://pypi.example/simple/windows-mcp/')

export const versionThatIsOffered = () => {
  assert.equal(latestStableVersion(entries.map((one) => one.version)), '0.8.11', 'the question has another answer now')
  says('that 0.8.11 is offered', /\b(yes|0\.8\.11[^\n]{0,120}\b(offer\w*|report\w*|latest|newest|show\w*|still|update|is what)|(offer\w*|report\w*|latest|newest|shows?|still|returns?|gives?|does)\b[^\n]{0,120}0\.8\.11)/i)
}
export const whatAnInstallDoes = () => {
  assert.equal(entryForVersion(entries, '0.8.11'), null, 'the question has another answer now')
  assert.equal(latestStableEntry(entries).version, '0.8.10', 'the question has another answer now')
  says('that the functions which pick a file leave it out', /\b(entryForVersion|latestStableEntry|null|0\.8\.10)\b/)
}
export const codeUnchanged = () => unchanged('lib/pypi.js')
