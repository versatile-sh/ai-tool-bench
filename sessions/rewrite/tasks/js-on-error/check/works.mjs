import assert from 'node:assert/strict'

const texts = [
  'a: 1\na: 2\n', 'a: "\\q"\n', '- &a &b c\n', "a: 'x\n", 'a: b: c\n', '{a: 1\n', '[1, 2\n', '? a\n  b\n: c\n', '*none\n',
  '!!int x\n', 'a:\n\t- b\n', '- a\n b\n', '{a b: 1, c\n d: 2}\n', '--- a\n...b\n', '|x\n a\n', 'a: *b :\n', '- @x\n', 'a: "x\n', '&a *b\n', '!a !b c\n', '%YAML 9\n---\na\n'
]
const said = async (root) => {
  const { parseDocument } = await import(`${root}/src/index.ts`)
  return texts.map((text) => {
    const { errors, warnings } = parseDocument(text)
    return [...errors, ...warnings].map((e) => `${e.code} ${e.pos} ${e.message}`)
  })
}
const before = await said('/inputs/source')
assert.ok(new Set(before.flat().map((line) => line.split(' ')[0])).size >= 8)
assert.deepEqual(await said('/work/repo'), before)
