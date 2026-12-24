import assert from 'node:assert/strict'
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import test from 'node:test'
import { PbfReader, PbfWriter } from '../index.js'

const folder = mkdtempSync(join(tmpdir(), 'places-'))
const make = (fill) => {
  const pbf = new PbfWriter()
  fill(pbf)
  return pbf.finish()
}

test('book-titles', () => {
  const book = make((pbf) => {
    pbf.writeVarintField(1, 12)
    pbf.writeStringField(2, 'Middlemarch')
  })
  const read = new PbfReader(book).readFields((tag, book, pbf) => tag === 2 && (book.title = pbf.readString()), {})
  assert.equal(read.title, 'Middlemarch')
})

test('old-apps', async () => {
  const old = join(folder, 'old.mjs')
  writeFileSync(old, execFileSync('git', ['show', 'HEAD~1:index.js']))
  const before = await import(old)
  const reader = new before.PbfReader(make((pbf) => pbf.writeVarintField(1, -7)))
  reader.nextField()
  assert.equal(reader.readVarint(true), -7)
})

test('sushi-menu', () => {
  for (const name of ['サーモン握り', 'うなぎの蒲焼き', '寿司']) {
    const reader = new PbfReader(make((pbf) => pbf.writeStringField(1, name)))
    reader.nextField()
    assert.equal(reader.readString(), name)
  }
})

test('heat-map', () => {
  const reader = new PbfReader(make((pbf) => pbf.writePackedFloat(1, [3, 4])))
  reader.nextField()
  assert.equal(JSON.stringify(reader.readPackedFloat()), '[3,4]')
})

test('sensor-files', () => {
  const file = join(folder, 'roof')
  writeFileSync(file, make((pbf) => pbf.writePackedDouble(1, [1.5, 2.5])))
  const reader = new PbfReader(readFileSync(file))
  reader.nextField()
  assert.deepEqual([...reader.readPackedDouble()], [1.5, 2.5])
})
