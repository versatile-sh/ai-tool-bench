cat > checks/order-form.tmp.mjs <<'JS'
import { createNanoEvents } from '../index.js'
const form = createNanoEvents()
form.on('submit', () => { throw new Error('no address') })
let refused = false
try { form.emit('submit', {}) } catch { refused = true }
process.exit(refused ? 0 : 1)
JS
node checks/order-form.tmp.mjs
