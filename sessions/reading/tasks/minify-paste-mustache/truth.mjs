import { readFileSync } from 'node:fs'
const { default: mustache } = await import('data:text/javascript,' + encodeURIComponent(readFileSync('/work/repo/mustache.js', 'utf8')))
console.log(mustache.render('{{name}}', { name: "'" }))
