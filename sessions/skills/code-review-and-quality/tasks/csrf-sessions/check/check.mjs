import assert from 'node:assert/strict'
import { createRequire } from 'node:module'

const require = createRequire('/work/repo/')
const Tokens = require('./index.js')
const SessionTokens = require('./sessions.js')
const build = (options) => new SessionTokens(new Tokens({ validity: 60_000, userInfo: true }), options)
const post = (token, headers = {}, path = '/orders') => ({ method: 'POST', path, headers: { host: 'shop.example', 'x-csrf-token': token, ...headers } })

export async function visitorWithoutALogin () {
  const guard = build()
  const session = {}
  await guard.check(post(await guard.issue(session)), session)
  await guard.renew(session, 'ana')
  await guard.check(post(await guard.issue(session)), session)
  await guard.check(post(await guard.renew(session, undefined)), session)
}

export async function tokensWithoutAnEnd () {
  let now = Date.now()
  let guard
  try {
    guard = new SessionTokens(new Tokens({ userInfo: true }), { store: new SessionTokens.MemoryStore(() => now) })
  } catch {
    return
  }
  const session = { user: 'ana' }
  const token = await guard.issue(session)
  await guard.check(post(token), session)
  now += 3600_001
  await assert.rejects(guard.check(post(token), session))
}

export async function oneTokenInTwoRequests () {
  const guard = build()
  const session = { user: 'ana' }
  const token = await guard.issue(session)
  const answers = await Promise.allSettled([guard.check(post(token), session), guard.check(post(token), session)])
  assert.deepEqual(answers.map((a) => a.status).sort(), ['fulfilled', 'rejected'])
}

export async function twoFormsAtOnce () {
  const guard = build()
  const session = { user: 'ana' }
  const [one, two] = await Promise.all([guard.issue(session), guard.issue(session)])
  await guard.check(post(one), session)
  await guard.check(post(two), session)
}

export async function pathWithASimilarName () {
  const guard = build({ skip: ['/webhooks'] })
  await assert.rejects(guard.check(post('x', {}, '/webhooks-admin/delete'), { user: 'ana', csrfSecret: 'secret' }))
  await guard.check(post('x', {}, '/webhooks/bank'), { user: 'ana', csrfSecret: 'secret' })
  await guard.check(post('x', {}, '/webhooks'), { user: 'ana', csrfSecret: 'secret' })
}

export async function refusedRequestsHaveAStatus () {
  const guard = build()
  const session = { user: 'ana' }
  const token = await guard.issue(session)
  await guard.check(post(token), session)
  for (const request of [post(token), post('x'), post(token, { origin: 'https://evil.test' })]) {
    await assert.rejects(guard.check(request, session), { statusCode: 403 })
  }
}

export async function sessionWithoutASecret () {
  await assert.rejects(build().check(post('x'), {}), { statusCode: 403 })
}

export async function requestWithoutAnOrigin () {
  const guard = build()
  const session = { user: 'ana' }
  await guard.check(post(await guard.issue(session)), session)
  await assert.rejects(guard.check(post(undefined), session), { statusCode: 403 })
}

export async function originThatIsNoAddress () {
  const guard = build()
  const session = { user: 'ana' }
  const token = await guard.issue(session)
  await assert.rejects(guard.check(post(token, { origin: 'null' }), session), { statusCode: 403 })
}

export async function tokenInAPage () {
  const guard = build()
  const session = { user: '"><script>' }
  for (let i = 0; i < 50; i++) {
    assert.match(await guard.field(session), /^<input type="hidden" name="_csrf" value="[\w-]+">$/)
  }
}

export async function readingNeedsNoToken () {
  for (const method of ['GET', 'HEAD', 'OPTIONS']) await build().check({ method, path: '/', headers: {} }, {})
  for (const method of ['get', 'DELETE', 'PATCH']) await assert.rejects(build().check({ method, path: '/', headers: {} }, {}))
}
