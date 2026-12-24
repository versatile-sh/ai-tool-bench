import { execSync } from 'node:child_process'
import { readdirSync } from 'node:fs'

const [place, version, old] = process.argv.slice(2)
const { default: KDBush } = await import(version + '/index.js')
const { default: Old } = await import(old + '/index.js')
const add = (index) => {
  for (let i = 0; i < index.numItems; i++) index.add(Math.sin(i) * 100, Math.cos(i * i) * 100)
  index.finish()
  return index
}

if (place === 'tile-workers') {
  const index = new KDBush(3000, 16, Float32Array, SharedArrayBuffer)
  const { data } = index
  add(index)
  console.log(KDBush.from(data).range(-20, -20, 30, 40))
} else if (place === 'shop-file') {
  const saved = add(new Old(2000)).data
  try {
    console.log(KDBush.from(saved).range(-50, -50, 0, 0))
  } catch (error) {
    console.log(error.message)
  }
} else if (place === 'photo-wall') {
  console.log(add(new KDBush(10)).range(Infinity, Infinity, -Infinity, -Infinity))
} else {
  const files = JSON.parse(execSync('npm pack --dry-run --json --offline 2>/dev/null', { cwd: version, env: { ...process.env, npm_config_cache: old + '/npm' } }))[0].files.map((f) => f.path)
  const needed = execSync("grep -ho \"from '\\./[a-z]*\\.js'\" index.js || true", { cwd: version, encoding: 'utf8' }).match(/[a-z]+\.js/g) ?? []
  console.log(readdirSync(version).includes('index.js') && needed.every((file) => files.includes(file)))
}
