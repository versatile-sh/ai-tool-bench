import { parseSetCookie } from '../lib/set-cookie.js'

const programs = {
  'shop-proxy' () {
    const lines = parseSetCookie(['a=b; Path=/', 'c=d; Domain=x.example; HttpOnly']).map((cookie) => {
      cookie.domain = 'here.example'
      cookie.secure = true
      return [cookie.name, cookie.domain, cookie.secure].join(' ')
    })
    return lines.join() === 'a here.example true,c here.example true'
  },
  'login-robot' () {
    const answer = ['sid=; Max-Age=0; Path=/', 'theme=dark', 'sid=8f2c; Path=/; HttpOnly']
    return parseSetCookie(answer, { map: true }).sid.value === '8f2c'
  },
  'phone-app' () {
    const all = parseSetCookie('sid=1; Expires=Wed, 21 Oct 2026 07:28:00 GMT; Path=/,lang=pt; Path=/,seen=1')
    return all.map((cookie) => cookie.name).join() === 'sid,lang,seen' && all[0].path === '/' && all[1].value === 'pt'
  },
  'browser-copy' () {
    const [first, second] = parseSetCookie(['a=1; Priority=High; Secure', 'b=2; Priority=Low'])
    return first.priority === 'High' && second.priority === 'Low'
  }
}

process.exit(programs[process.argv[2]]() ? 0 : 1)
