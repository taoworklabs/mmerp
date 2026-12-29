// Proves scripts/go-test.mjs fails when no selected test passed, on the planted outcomes
// in scripts/go-test-fixtures.
import { spawnSync } from 'node:child_process'

const root = new URL('..', import.meta.url).pathname
const cases = [
  ['TestPass', true, '1 passed, 0 failed, 0 skipped'],
  ['TestSubtestsMixed', true, '1 passed, 0 failed, 1 skipped'],
  ['TestPass|TestSkip', true, '1 passed, 0 failed, 1 skipped'],
  ['TestPass/sub', true, '1 passed, 0 failed, 0 skipped'],
  ['TestPass/nosuch', false, 'nothing matched'],
  ['TestLeaf/nosuch', false, 'nothing matched'],
  ['(TestLeaf|TestPass)/(sub|x/y)', true, '1 passed, 0 failed, 0 skipped'],
  ['TestNoSuchTest|TestLeaf/nosuch', false, 'refused'],
  ['TestLeaf/[|]', false, 'refused'],
  ['TestLeaf/(a\\)|b)', false, 'refused'],
  ['TestLongOutput', false, 'go-test: 0 passed, 1 failed, 0 skipped'],
  ['TestNoSuchTest', false, 'nothing matched'],
  ['TestSkip', false, 'every match was skipped'],
  ['TestSubtestsSkip', false, '0 passed, 0 failed, 2 skipped'],
  ['TestFail', false, 'planted failure'],
  ['TestPanic', false, 'planted panic'],
]

let failed = false
for (const [run, ok, text] of cases) {
  const r = spawnSync('node', ['scripts/go-test.mjs', '-tags', 'gotestfixture', '-run', run, './scripts/go-test-fixtures'], { cwd: root, encoding: 'utf8', maxBuffer: 1 << 26 })
  if ((r.status === 0) === ok && (r.stdout + r.stderr).includes(text)) continue
  failed = true
  console.error(`check-go-test: ${run}: exit ${r.status}, want ${ok ? '0' : 'non-zero'} and "${text}"\n${r.stdout}${r.stderr}`)
}
if (failed) process.exit(1)
console.log(`check-go-test: ok, all ${cases.length} planted outcomes told apart`)
