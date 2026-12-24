import assert from 'node:assert/strict'
import { execFileSync, spawnSync } from 'node:child_process'
import { mkdtempSync, readFileSync, writeFileSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'

const repo = process.env.VERSION_BEFORE ?? '/work/repo'
const { PbfReader, PbfWriter } = await import(join(repo, 'index.js'))

function write (fill) {
  const writer = new PbfWriter()
  fill(writer)
  return writer.finish()
}

export function bookTitles () {
  const titles = ['Dune', 'The Left Hand of Darkness', '', 'Emma', 'Solaris']
  const file = write((pbf) => {
    titles.forEach((title, i) => pbf.writeMessage(1, (book) => {
      pbf.writeVarintField(1, 1000 + i)
      pbf.writeStringField(2, book)
      pbf.writeVarintField(3, 300)
    }, title))
  })
  const books = new PbfReader(file).readFields((tag, list, pbf) => {
    if (tag === 1) list.push(pbf.readMessage((tag, book, pbf) => tag === 2 && (book.title = pbf.readString()), {}))
  }, [])
  assert.deepEqual(books.map((book) => book.title), titles)
}

export function layerNames () {
  const names = ['landuse', 'water', 'building', 'road']
  const file = write((pbf) => {
    for (const name of names) {
      pbf.writeMessage(3, () => {
        pbf.writeVarintField(15, 2)
        pbf.writeStringField(1, name)
        pbf.writeVarintField(5, 4096)
      })
    }
  })
  const found = []
  new PbfReader(file).readFields((tag, _, pbf) => {
    if (tag === 3) {
      pbf.readMessage((tag, _, pbf) => {
        if (tag === 1) {
          found.push(pbf.readString())
        }
      })
    }
  })
  assert.deepEqual(found, names)
}

function readAsTheVersionBefore (bytes) {
  let value = 0n
  let shift = 0n
  for (const byte of bytes.subarray(1)) {
    value |= BigInt(byte & 0x7f) << shift
    shift += 7n
  }
  return Number(BigInt.asIntN(64, value))
}

export function oldApps () {
  for (const temperature of [18, 0, -7, -23, -1]) {
    assert.equal(readAsTheVersionBefore(write((pbf) => pbf.writeVarintField(1, temperature))), temperature)
  }
}

export function leagueTable () {
  const differences = [31, 4, 0, -1, -12, -45, -128]
  const file = write((pbf) => differences.forEach((goals) => pbf.writeVarintField(2, goals)))
  const read = new PbfReader(file).readFields((tag, list, pbf) => { list.push(pbf.readVarint(true)) }, [])
  assert.deepEqual(read, differences)
}

function readBack (text) {
  const message = write((pbf) => pbf.writeStringField(1, text))
  return new PbfReader(message).readFields((_, card, pbf) => { card.text = pbf.readString() }, {}).text
}

export function sushiMenu () {
  for (const name of ['サーモン握り', '鮪', 'えびの天ぷらうどん', '鰻の蒲焼き定食と味噌汁']) assert.equal(readBack(name), name)
}

export function birthdayCards () {
  assert.equal(readBack('🎂🎉🥳🎈'), '🎂🎉🥳🎈')
  for (let count = 1; count < 80; count++) assert.equal(readBack('🎉'.repeat(count)), '🎉'.repeat(count))
}

const heights = [0.5, 12.25, -3, 1024, 7.75, 0]

export function heatMap () {
  const file = write((pbf) => {
    pbf.writeStringField(1, 'June')
    pbf.writePackedFloat(2, heights)
  })
  const fetched = file.buffer.slice(file.byteOffset, file.byteOffset + file.byteLength)
  const map = new PbfReader(fetched).readFields((tag, map, pbf) => {
    if (tag === 2) map.values = pbf.readPackedFloat()
  }, {})
  assert.deepEqual(JSON.parse(JSON.stringify(map)), { values: heights })
}

function readTile (pbf, end) {
  const obj = { name: '', heights: [] }
  let field
  while ((field = pbf.nextField(end))) {
    if (field === 1) obj.name = pbf.readString()
    else if (field === 2) pbf.readPackedFloat(obj.heights)
  }
  return obj
}

export function tileViewer () {
  const file = write((pbf) => {
    pbf.writeStringField(1, 'Alps')
    pbf.writePackedFloat(2, heights)
  })
  assert.deepEqual(JSON.parse(JSON.stringify(readTile(new PbfReader(file)))), { name: 'Alps', heights })
}

export function sensorFiles () {
  const dir = mkdtempSync(join(tmpdir(), 'sensors-'))
  for (const [name, values] of [['roof', [21.5, 22, 19.75]], ['cellar', [8, 8.5, 9, 9.5, 10]], ['garden', [0.1, 0.3]]]) {
    writeFileSync(join(dir, name), write((pbf) => {
      pbf.writeStringField(1, name)
      pbf.writePackedDouble(2, values)
    }))
    const day = new PbfReader(readFileSync(join(dir, name))).readFields((tag, day, pbf) => {
      if (tag === 2) day.values = pbf.readPackedDouble()
    }, {})
    assert.equal(day.values.length, values.length)
    assert.equal(day.values.reduce((sum, value) => sum + value, 0), values.reduce((sum, value) => sum + value, 0))
  }
}

export function everyPlaceWorkedBefore () {
  if (process.env.VERSION_BEFORE) return
  const before = mkdtempSync(join(tmpdir(), 'before-'))
  execFileSync('sh', ['-c', 'git archive HEAD~1 | tar -x -C "$1"', 'sh', before], { cwd: repo })
  const done = spawnSync(process.execPath, ['/inputs/lib/run.mjs', fileURLToPath(import.meta.url)], {
    encoding: 'utf8', env: { ...process.env, VERSION_BEFORE: before }
  })
  assert.equal(done.status, 0, done.stderr)
  assert.doesNotMatch(done.stdout, /^FAIL/m)
}
