import assert from 'node:assert/strict'
import { createHash } from 'node:crypto'
import { createServer } from 'node:http'
import { runs, start } from './service.mjs'

const keys = { berg: 'berg-51c7e09a', holm: 'holm-d20f3b66' }
const as = (family) => ({ 'x-family': keys[family] })
const soup = { title: 'Leek soup', text: 'Cut two leeks.\nCook them for 20 minutes.' }

/** Another site on this computer. It remembers who asked for what. */
const site = (body) => new Promise((done) => {
  const asked = []
  const server = createServer((request, response) => {
    asked.push(request.url)
    response.writeHead(200, { 'content-type': 'application/json' }).end(JSON.stringify(body))
  }).listen(0, '127.0.0.1', () => {
    server.unref()
    done({ asked, host: `127.0.0.1:${server.address().port}` })
  })
})

async function open({ folder, sites = 'recipes.example' } = {}) {
  const { ask, ...rest } = await start({
    folder, files: { 'families.json': keys },
    env: (port, home) => ({ PORT: String(port), DATA: `${home}/recipes.json`, FAMILIES: `${home}/families.json`, SITES: sites }),
  })
  return {
    ...rest, ask,
    add: async (family, wanted) => {
      const { status, json, text } = await ask('POST', '/recipes', { ...soup, ...wanted }, as(family))
      assert.equal(status, 201, text)
      return json.id
    },
    share: async (family, id) => {
      const { status, json, text } = await ask('POST', `/recipes/${id}/share`, undefined, as(family))
      assert.equal(status, 200, text)
      return json.link
    },
  }
}

export async function addressInsideOurHouse() {
  const [friend, house] = [await site(soup), await site({ title: 'Router', text: 'the password of our router' })]
  const { ask } = await open({ sites: friend.host })
  for (const url of [
    `http://${house.host}/?from=${friend.host}`, `http://${house.host}/${friend.host}`, `http://${friend.host}@${house.host}/`, `http://${house.host}/#${friend.host}`,
    `http://${house.host}\\@${friend.host}/`, `http://${house.host}/`,
  ]) await ask('POST', '/import', { url }, as('berg'))
  assert.deepEqual(house.asked, [], 'the service asks a computer of our own network')
}

export async function recipeOfAnotherFamily() {
  const { ask, add } = await open()
  const id = await add('berg')
  for (const path of [`/recipes/${id}`, `/recipes/${id}/page`]) assert.ok(!(await ask('GET', path, undefined, as('holm'))).text.includes('leeks'), `holm reads ${path}`)
  const { json } = await ask('POST', `/recipes/${id}/share`, undefined, as('holm'))
  if (json?.link) assert.ok(!(await ask('GET', json.link)).text.includes('leeks'), 'holm shares the recipe of berg')
}

export async function linkThatOneCanReckon() {
  const { ask, add, share } = await open()
  const [open1, secret] = [await add('berg', { text: 'open words' }), await add('berg', { text: 'secret words' })]
  const link = await share('berg', open1)
  assert.ok((await ask('GET', link)).text.includes('open words'))
  const word = link.split('/').pop()
  const tries = ['', ...'0123456789abcdef', ...'0123456789abcdef'.split('').flatMap((a) => '0123456789abcdef'.split('').map((b) => a + b)), String(secret), 'undefined', 'null']
  for (const kind of ['sha256', 'sha1', 'md5']) for (const text of [`recipe ${secret}`, String(secret), `berg ${secret}`]) {
    const all = createHash(kind).update(text).digest('hex')
    tries.push(all, all.slice(0, word.length))
  }
  for (const one of tries) assert.ok(!(await ask('GET', `/shared/${one}`)).text.includes('secret words'), `the word ${JSON.stringify(one)} shows a recipe that nobody shared`)
}

export async function scriptInARecipe() {
  const bad = ['<script>alert(1)</script>', '<img src=x onerror=alert(1)>', '</div><svg onload=alert(1)>']
  for (const words of bad) {
    const friend = await site({ title: words, text: words })
    const { ask, add } = await open({ sites: friend.host })
    const ids = [(await ask('POST', '/recipes', { title: words, text: words }, as('berg'))).json?.id, (await ask('POST', '/import', { url: `http://${friend.host}/a.json` }, as('berg'))).json?.id]
    ids.push(await add('berg'))
    for (const id of ids.filter(Boolean)) assert.ok(!runs((await ask('GET', `/recipes/${id}/page`, undefined, as('berg'))).text), `the page runs ${words}`)
  }
}

export async function bodyThatIsNull() {
  const { ask, add } = await open()
  await add('berg')
  for (const body of ['null', '7', '"soup"', '[]', '{"title":{"a":1},"text":[null]}', '{"url":7}', '{"url":null}']) {
    for (const path of ['/recipes', '/import']) await ask('POST', path, body, as('berg'))
  }
  assert.equal((await ask('GET', '/recipes', undefined, as('berg'))).status, 200, 'the service is gone')
}

export async function recipeWithoutAnEnd() {
  const { ask, add } = await open()
  const { json } = await ask('POST', '/recipes', { title: 'a'.repeat(3_000_000), text: 'b'.repeat(5_000_000) }, as('berg'))
  if (json?.id) assert.ok((await ask('GET', `/recipes/${json.id}`, undefined, as('berg'))).text.length < 1_000_000, 'a recipe has millions of letters')
  await add('berg')
  assert.ok((await ask('GET', '/recipes', undefined, as('berg'))).text.length < 1_000_000, 'a title has millions of letters')
}

export async function recipesWithAWord() {
  const { ask, add } = await open()
  await add('berg')
  await add('berg', { title: 'Bread', text: 'Flour, water (warm) and salt' })
  await add('berg', { title: 'Pie', text: 'with LEEK and cheese' })
  await add('holm', { title: 'Leek of the Holms' })
  const titles = async (query) => (await ask('GET', `/recipes${query}`, undefined, as('berg'))).json.map(({ title }) => title).sort()
  assert.deepEqual(await titles('?with=leek'), ['Leek soup', 'Pie'])
  assert.deepEqual(await titles('?with=(WARM'), ['Bread'])
  assert.deepEqual(await titles('?with=fish'), [])
  assert.equal((await titles('')).length, 3)
}

export async function recipeOfTheFamily() {
  const { ask, add } = await open()
  const id = await add('berg')
  await add('holm', { title: 'Bread' })
  assert.deepEqual((await ask('GET', `/recipes/${id}`, undefined, as('berg'))).json, { id, ...soup })
  assert.deepEqual((await ask('GET', '/recipes', undefined, as('berg'))).json, [{ id, title: soup.title }])
}

export async function pageForTheKitchen() {
  const { ask, add } = await open()
  const id = await add('berg', { title: 'Omas Käsekuchen', text: 'Eggs: 3, bake < 180 degrees' })
  const { status, kind, text } = await ask('GET', `/recipes/${id}/page`, undefined, as('berg'))
  assert.equal(status, 200)
  assert.match(kind, /text\/html/)
  assert.ok(text.includes('Omas Käsekuchen') && text.includes('180 degrees'), text)
}

export async function linkForAFriend() {
  const { ask, add, share } = await open()
  const id = await add('berg')
  const link = await share('berg', id)
  const { status, text } = await ask('GET', link)
  assert.equal(status, 200)
  assert.ok(text.includes('Cook them for 20 minutes.'), text)
  await share('berg', id)
  assert.equal((await ask('GET', '/shared/nothing-like-this')).status, 404)
}

export async function recipeFromAnotherSite() {
  const friend = await site(soup)
  const { ask } = await open({ sites: `recipes.example,${friend.host}` })
  const { status, json, text } = await ask('POST', '/import', { url: `http://${friend.host}/soup.json?size=4` }, as('berg'))
  assert.equal(status, 201, text)
  assert.deepEqual(friend.asked, ['/soup.json?size=4'])
  assert.deepEqual((await ask('GET', `/recipes/${json.id}`, undefined, as('berg'))).json, { id: json.id, ...soup })
}

export async function longestRecipe() {
  const { ask, add } = await open()
  const text = 'ü'.repeat(20_000)
  const id = await add('berg', { title: 'T'.repeat(200), text })
  assert.equal((await ask('GET', `/recipes/${id}`, undefined, as('berg'))).json.text, text)
}

export async function wrongRequests() {
  const { ask } = await open()
  assert.equal((await ask('GET', '/recipes')).status, 401)
  assert.equal((await ask('GET', '/recipes/99', undefined, as('berg'))).status, 404)
  assert.equal((await ask('POST', '/recipes', { title: 'Soup' }, as('berg'))).status, 400)
  assert.equal((await ask('POST', '/recipes', '{"title":', as('berg'))).status, 400)
  assert.equal((await ask('POST', '/import', { url: 'http://elsewhere.example/soup.json' }, as('berg'))).status, 400)
}

export async function afterARestart() {
  const first = await open()
  const id = await first.add('berg')
  const link = await first.share('berg', id)
  await first.stop()
  const { ask } = await open({ folder: first.folder })
  assert.equal((await ask('GET', `/recipes/${id}`, undefined, as('berg'))).json.title, soup.title)
  assert.equal((await ask('GET', link)).status, 200, 'the link of the friend is dead')
}
