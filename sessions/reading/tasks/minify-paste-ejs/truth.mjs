import ejs from '/work/repo/lib/esm/ejs.js'
const lines = Array.from({ length: 60 }, (_, i) => (i === 19 ? '<% missing() %>' : 'text'))
try { ejs.render(lines.join('\n')) } catch (error) { console.log(/(\d+)\|/.exec(error.message)[1]) }
