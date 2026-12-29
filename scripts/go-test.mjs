// Runs go test on what the caller picked and fails unless a test really passed: go test
// itself exits 0 when -run matches nothing and when every match is skipped.
// Usage: node scripts/go-test.mjs [go test flags] <packages>
import { spawn } from 'node:child_process'
import { createInterface } from 'node:readline'

const args = process.argv.slice(2)

// To look for a subtest go runs every test that could hold it, and those pass without it: with
// -run TestX/case only results at that depth count. A pattern whose depth is unclear is refused.
const runFlags = args.filter((a) => /^--?(test\.)?run(=|$)/.test(a))
const run = runFlags.length ? (args[args.indexOf('-run') + 1] ?? '') : ''
let bare = run
while (/\([^()]*\)/.test(bare)) bare = bare.replace(/\([^()]*\)/g, '')
if (runFlags.length > 1 || (runFlags.length && runFlags[0] !== '-run') || (run.includes('/') && (/[[\]\\]/.test(run) || bare.includes('|')))) {
  console.error('go-test: refused: pass one -run <pattern>; with a subtest it takes no [, ] or \\, and | only inside ( )')
  process.exit(2)
}
const depth = (s) => s.split('/').length - 1
const child = spawn('go', ['test', '-json', ...args], { stdio: ['ignore', 'pipe', 'inherit'] })

const output = new Map() // package and test -> lines, shown only when the test does not pass
const results = new Map() // package and test -> pass | fail | skip
const id = (e) => `${e.Package} ${e.Test}`
const show = (key) => {
  process.stdout.write((output.get(key) ?? []).join(''))
  output.delete(key)
}

for await (const line of createInterface({ input: child.stdout })) {
  let e
  try {
    e = JSON.parse(line)
  } catch {
    console.log(line)
    continue
  }
  if (e.Output !== undefined) {
    if (!e.Test) process.stdout.write(e.Output)
    else if (output.has(id(e))) output.get(id(e)).push(e.Output)
    else output.set(id(e), [e.Output])
  }
  if (!['pass', 'fail', 'skip'].includes(e.Action)) continue
  if (e.Test) {
    results.set(id(e), e.Action)
    if (e.Action === 'pass') output.delete(id(e))
    else show(id(e))
  } else if (e.Action === 'fail') {
    // A panic or a timeout ends the package with tests still open.
    for (const key of [...output.keys()]) if (key.startsWith(`${e.Package} `)) show(key)
  }
}
const code = await new Promise((done) => (child.exitCode === null && child.signalCode === null ? child.once('close', done) : done(child.exitCode)))

// A parent passes even when all its subtests are skipped, so only the innermost tests count.
const parents = new Set()
for (const key of results.keys()) {
  for (let i = key.indexOf('/', key.indexOf(' ')); i > 0; i = key.indexOf('/', i + 1)) parents.add(key.slice(0, i))
}
const count = { pass: 0, fail: 0, skip: 0 }
for (const [key, result] of results) if (!parents.has(key) && depth(key.slice(key.indexOf(' '))) >= depth(bare)) count[result]++
console.log(`go-test: ${count.pass} passed, ${count.fail} failed, ${count.skip} skipped`)

// exitCode, not exit(): exit() drops output still waiting in a pipe.
if (code !== 0) process.exitCode = code || 1
else if (count.pass === 0) {
  console.error(`go-test: no test passed for "${args.join(' ')}"; ${count.skip ? 'every match was skipped' : 'nothing matched'}`)
  process.exitCode = 1
}
