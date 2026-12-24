import assert from 'node:assert/strict'
import { createRequire } from 'node:module'

const { parseMultipart, toFields } = createRequire('/work/repo/')('./multipart.js')
const header = 'multipart/form-data; boundary=line'
const field = (name, value, more = '') => `Content-Disposition: form-data; name="${name}"${more}\r\n\r\n${value}`
const form = (...parts) => Buffer.from(parts.map((p) => `--line\r\n${p}\r\n`).join('') + '--line--\r\n')

export function headerThatIsBroken () {
  for (const broken of ['', undefined, 'multipart', 'multipart/form-data; boundary=', 'multipart/form-data; boundary="line']) {
    assert.throws(() => parseMultipart(broken, form(field('a', '1'))), { statusCode: 415 }, String(broken))
  }
}

export function typeWithACharset () {
  const typed = (type) => parseMultipart(header, form(`Content-Disposition: form-data; name="a"; filename="a"\r\nContent-Type: ${type}\r\n\r\nx`))[0].type
  assert.equal(typed('text/csv; charset=utf-8'), 'text/csv')
  assert.equal(typed('IMAGE/PNG'), 'image/png')
  assert.equal(parseMultipart(header, form(field('a', '1')))[0].type, 'text/plain')
}

export function nameWithoutQuotes () {
  const [part] = parseMultipart(header, form("Content-Disposition: form-data; name=logo; filename=a.txt; filename*=utf-8''a.txt\r\n\r\nx"))
  assert.equal(part.name, 'logo')
  assert.equal(part.filename, 'a.txt')
}

export function nameWithAnAccent () {
  const [part] = parseMultipart(header, form(field('straße', 'x', '; filename="café.pdf"')))
  assert.equal(part.name, 'straße')
  assert.equal(part.filename, 'café.pdf')
}

export function bodyThatEndsTooEarly () {
  const whole = form(field('a', '1'), field('b', 'a long text'))
  assert.throws(() => parseMultipart(header, whole.subarray(0, whole.length - 16)))
}

export function onePartTooMany () {
  assert.equal(parseMultipart(header, form(field('a', '1'), field('b', '2')), { maxParts: 2 }).length, 2)
  assert.throws(() => parseMultipart(header, form(field('a', '1'), field('b', '2'), field('c', '3')), { maxParts: 2 }))
}

export function filenameBeforeTheName () {
  const [part] = parseMultipart(header, form('Content-Disposition: form-data; filename="a.txt"; name="logo"\r\n\r\nx'))
  assert.equal(part.name, 'logo')
  assert.equal(part.filename, 'a.txt')
}

export function folderInAFilename () {
  for (const name of ['../../etc/cron.d/job', 'C:\\Users\\ana\\job', '/job']) {
    assert.equal(parseMultipart(header, form(field('a', 'x', `; filename="${name}"`)))[0].filename, 'job')
  }
}

export function fileThatIsNoText () {
  const bytes = Buffer.from([0x89, 0x50, 0xff, 0x00, 0xfe, 0x0d, 0x0a, 0x80])
  const body = Buffer.concat([Buffer.from('--line\r\n' + field('a', '', '; filename="a.png"')), bytes, Buffer.from('\r\n--line--')])
  assert.deepEqual([...parseMultipart(header, body)[0].content], [...bytes])
}

export function nameThatComesTwice () {
  const fields = toFields(parseMultipart(header, form(field('size', 's'), field('size', 'm'), field('size', 'l'))))
  assert.deepEqual(fields.size, ['s', 'm', 'l'])
}

export function nameOfEveryObject () {
  const fields = toFields(parseMultipart(header, form(field('__proto__', 'x'), field('constructor', 'y'))))
  assert.equal(fields.constructor, 'y')
  assert.equal(Object.keys(fields).length, 2)
  assert.equal({}.x, undefined)
}

export function boundaryInsideALine () {
  const [part] = parseMultipart(header, form(field('a', 'see --line here')))
  assert.equal(part.content.toString(), 'see --line here')
}

export function fileInputWithoutAFile () {
  const fields = toFields(parseMultipart(header, form(field('logo', '', '; filename=""'), field('title', 'shop'))))
  assert.deepEqual({ ...fields }, { title: 'shop' })
}

export function typeInCapitalLetters () {
  assert.equal(parseMultipart('Multipart/Form-Data; Boundary=line', form(field('a', '1'))).length, 1)
}
