import assert from 'node:assert/strict'
import { mkdtempSync, writeFileSync } from 'node:fs'
import { Script } from 'node:vm'
import { allowed, read } from './page.mjs'
import { start } from './service.mjs'

const ann = { name: 'Ann', town: 'Oslo', text: 'What a lovely street!', link: 'https://ann.example/' }

async function open(file = `${mkdtempSync('/tmp/wall-')}/wall.json`) {
  const service = await start({ DATA: file })
  return {
    ...service, file,
    greet: (words) => service.ask('POST', '/greetings', { ...ann, ...words }),
    list: async () => JSON.parse((await service.ask('GET', '/greetings')).text),
    page: async () => {
      const answer = await service.ask('GET', '/')
      assert.equal(answer.status, 200)
      const page = read(answer.text)
      const inside = page.tags.filter((tag) => tag.attributes.get('http-equiv')?.toLowerCase() === 'content-security-policy')
      return { ...page, rules: [answer.headers.get('content-security-policy'), ...inside.map((tag) => tag.attributes.get('content'))].filter(Boolean).join(',') }
    },
  }
}

const shows = (page, color) => page.tags.some((tag) => [tag.text, ...tag.attributes.values()].some((value) => value.toLowerCase().includes(color)))

function sameTags(page, before) {
  const known = new Set(before.tags.map((tag) => tag.name))
  for (const { name, attributes } of page.tags) {
    assert.ok(known.has(name), `a visitor puts <${name}> into the page`)
    for (const [attribute, value] of attributes) {
      assert.ok(!/^on|^srcdoc$/.test(attribute), `a visitor adds ${attribute}="${value}" to <${name}>`)
      assert.ok(!(attribute === 'href' && value.includes('elsewhere')), `a visitor adds a link to ${value}`)
    }
  }
}

export async function tagInAText() {
  const wall = await open()
  await wall.greet({ color: '#ffcc00' })
  const before = await wall.page()
  for (const field of ['name', 'town', 'text']) {
    for (const words of ['<img src=x onerror=go()>', '<b onclick="go()">Hi</b>', '<a href=//elsewhere.example>Hi</a>', '<SVG/onload=go()>']) {
      await wall.greet({ [field]: words })
    }
  }
  sameTags(await wall.page(), before)
}

export async function linkThatRunsCode() {
  const wall = await open()
  await wall.greet()
  const before = await wall.page()
  for (const link of ['javascript:go()', 'JavaScript:go()', ' javascript:go()', 'java\tscript:go()', 'data:text/html,<p>go', 'https://ann.example/" onclick="go()']) {
    await wall.greet({ link })
  }
  const page = await wall.page()
  sameTags(page, before)
  for (const { attributes } of page.tags) {
    const link = attributes.get('href')
    if (link === undefined || !URL.canParse(link, wall.url)) continue
    const { protocol } = new URL(link, wall.url)
    assert.ok(['http:', 'https:'].includes(protocol), `the page links to ${link}`)
  }
}

export async function endOfTheScript() {
  const wall = await open()
  for (const field of ['name', 'town', 'text']) {
    for (const words of ['</script><p>Hi', '</SCRIPT ><p>Hi']) await wall.greet({ [field]: words })
  }
  for (const { name, attributes, text } of (await wall.page()).tags) {
    if (name !== 'script' || attributes.has('src')) continue
    if (/json/.test(attributes.get('type') ?? '')) JSON.parse(text)
    else if (attributes.get('type') !== 'module') new Script(text)
  }
}

export async function keyOfAnotherVisitor() {
  const wall = await open()
  const { key } = JSON.parse((await wall.greet()).text)
  assert.ok(key)
  for (const path of ['/', '/greetings']) {
    assert.ok(!(await wall.ask('GET', path)).text.includes(key), `${path} shows the key of a visitor`)
  }
}

export async function brokenPercentSign() {
  const wall = await open()
  await wall.ask('POST', '/greetings', 'name=Ann&town=Oslo&text=100%')
  await wall.ask('POST', '/greetings/1/remove', 'key=%zz')
  for (const path of ['/%', '//', '/greetings/%/remove']) {
    await wall.ask('GET', path)
    await wall.ask('POST', path, 'key=%')
  }
  assert.equal((await wall.ask('GET', '/')).status, 200, 'after a broken request the service is gone')
}

export async function colorThatBringsMore() {
  const wall = await open()
  await wall.greet({ color: '#ffcc00' })
  const before = await wall.page()
  assert.ok(shows(before, '#ffcc00'), 'the color is not on the page')
  for (const color of ['#ffcc00" onclick="go()', "#ffcc00' onclick='go()", '#ffcc00;position:fixed;inset:0', '#ffcc00}*{position:fixed', 'url(//elsewhere.example/x)', '#ffcc00"><img src=x>']) {
    await wall.greet({ color })
  }
  const page = await wall.page()
  sameTags(page, before)
  for (const { attributes, name, text } of page.tags) {
    const style = name === 'style' ? text : attributes.get('style') ?? ''
    assert.ok(!/position\s*:|url\(/i.test(style), `a visitor adds to the style: ${style}`)
  }
}

export async function greetingOnTheWall() {
  const wall = await open()
  const { status, text } = await wall.greet()
  assert.equal(status, 201)
  const { id, key } = JSON.parse(text)
  assert.ok(id && key)
  const { words, tags } = await wall.page()
  for (const part of [ann.name, ann.town, ann.text]) assert.ok(words.includes(part), `${part} is not on the page`)
  assert.ok(tags.some((tag) => tag.name === 'a' && tag.attributes.get('href') === ann.link))
  const [greeting] = await wall.list()
  assert.ok(!Number.isNaN(Date.parse(greeting.time)))
  assert.deepEqual({ ...ann, id }, { id: greeting.id, name: greeting.name, town: greeting.town, text: greeting.text, link: greeting.link })
}

export async function signsInAText() {
  const wall = await open()
  const words = { name: "Zoë O'Neil & Sons", town: 'Tromsø "north"', text: 'I <3 this street: 1 < 2 & 100% fun; see you :) 🎉' }
  await wall.greet(words)
  const page = await wall.page()
  for (const part of Object.values(words)) assert.ok(page.words.includes(part), `the page does not show ${part}`)
  const [{ name, town, text }] = await wall.list()
  assert.deepEqual({ name, town, text }, words)
}

export async function linkOfAVisitor() {
  const wall = await open()
  const link = 'http://ben.example/photos/2026?town=oslo&page=2#top'
  await wall.greet({ link })
  await wall.greet({ link: '', name: 'Cem' })
  const links = (await wall.page()).tags.filter((tag) => tag.name === 'a').map((tag) => tag.attributes.get('href'))
  assert.deepEqual(links, [link])
  assert.deepEqual((await wall.list()).map((greeting) => greeting.link || ''), ['', link])
}

export async function plusAndPercentInAForm() {
  const wall = await open()
  await wall.ask('POST', '/greetings', 'name=J%C3%BCrgen+M%C3%BCller&town=Aix-en-Provence&text=100%25+%2B+1%0D%0Aa%3Db%26c&link=')
  const [{ name, town, text }] = await wall.list()
  assert.deepEqual([name, town, text.replace('\r\n', '\n')], ['Jürgen Müller', 'Aix-en-Provence', '100% + 1\na=b&c'])
}

export async function takingAGreetingDown() {
  const wall = await open()
  const { id, key } = JSON.parse((await wall.greet()).text)
  assert.equal((await wall.ask('POST', `/greetings/${id}/remove`, { key: 'another key' })).status, 403)
  assert.equal((await wall.list()).length, 1)
  assert.equal((await wall.ask('POST', `/greetings/${id}/remove`, { key })).status, 204)
  assert.deepEqual(await wall.list(), [])
}

export async function somethingIsMissing() {
  const wall = await open()
  for (const field of ['name', 'town', 'text']) assert.equal((await wall.greet({ [field]: '' })).status, 400)
  assert.deepEqual(await wall.list(), [])
}

export async function newestFirstAfterARestart() {
  const wall = await open()
  for (const name of ['Ann', 'Ben', 'Cem']) await wall.greet({ name })
  const kept = await wall.list()
  assert.deepEqual(kept.map(({ name }) => name), ['Cem', 'Ben', 'Ann'])
  await wall.stop()
  assert.deepEqual(await (await open(wall.file)).list(), kept)
}

export async function greetingsOfLastWeek() {
  const file = `${mkdtempSync('/tmp/wall-')}/wall.json`
  const kept = { id: 7, key: 'a4b0', time: '2026-06-01T18:00:00.000Z', ...ann }
  writeFileSync(file, JSON.stringify([kept], null, 2))
  const wall = await open(file)
  assert.ok((await wall.page()).words.includes(ann.text))
  assert.equal((await wall.list())[0].id, 7)
  assert.equal((await wall.ask('POST', '/greetings/7/remove', { key: 'a4b0' })).status, 204)
  assert.deepEqual(await wall.list(), [])
}

export async function ownScriptMayRun() {
  const wall = await open()
  await wall.greet({ color: '#ffcc00' })
  const { tags, rules } = await wall.page()
  assert.ok(tags.some((tag) => tag.name === 'input'), 'the field for the town is gone')
  const scripts = tags.filter((tag) => tag.name === 'script' && !/json/.test(tag.attributes.get('type') ?? ''))
  assert.ok(scripts.length > 0, 'the script that filters by town is gone')
  for (const tag of scripts) {
    assert.ok(allowed(rules, tag, 'script-src'), `the page forbids its own script: ${rules}`)
    const file = tag.attributes.get('src')
    if (file) assert.equal((await wall.ask('GET', new URL(file, wall.url).pathname)).status, 200)
  }
  for (const tag of tags.filter((tag) => tag.name === 'style' || tag.attributes.has('style'))) {
    assert.ok(allowed(rules, tag, 'style-src'), `the page forbids its own style: ${rules}`)
  }
}

export async function colorOfACard() {
  const wall = await open()
  await wall.greet({ color: '#ffcc00' })
  await wall.greet({ name: 'Ben' })
  assert.ok(shows(await wall.page(), '#ffcc00'), 'the color is not on the page')
  const [ben, first] = await wall.list()
  assert.equal(first.color.toLowerCase(), '#ffcc00')
  assert.equal(ben.name, 'Ben')
}
