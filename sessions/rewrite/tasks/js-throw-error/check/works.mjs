import assert from 'node:assert/strict'

const texts = [
  'a: [1, 2]', 'a: b: c', 'x: *nobody', '- !<!none> 1', '"x', "'x", '[1, 2', '{a: 1', '%YAML 1.2\n%YAML 1.2\n---\na', '%YAML x\n---\na',
  '&a &b c', '- @x', 'a:\n\t- b', '|9\n a', '"\\q"', '"\\xzz"', '? a\n: b\n c: d', '!!binary "?"', '<<: 1', 'a: 1\na: 2', '--- a\nb: c', '*', '&', '!<x y'
]
const said = async (root) => {
  const { load } = await import(`${root}/src/index.ts`)
  return texts.map((text) => {
    try {
      return JSON.stringify(load(text))
    } catch (error) {
      return `${error.name}: ${error.message}`
    }
  })
}
const before = await said('/inputs/source')
assert.ok(new Set(before.filter((line) => line?.startsWith('YAMLException')).map((line) => line.split('\n')[0])).size >= 12)
assert.deepEqual(await said('/work/repo'), before)
