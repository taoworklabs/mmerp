// Every migrations/*.sql is named <UTC timestamp>_<module>_<description>.sql, declares no
// float column (money is bigint minor units, rates numeric), no timestamp without time zone
// (business dates are date, instants timestamptz) and no tenant column (business data is
// tenant-unaware). A migration already on the base branch (main) is never edited or deleted,
// and a new one sorts after all of them.
import { execFileSync } from 'node:child_process'
import { mkdtempSync, readFileSync, readdirSync, rmSync, writeFileSync, mkdirSync } from 'node:fs'
import { tmpdir } from 'node:os'
import { join } from 'node:path'

const NAME = /^\d{14}_[a-z]+_[a-z0-9_]+\.sql$/

// code drops comments and string literals, so prose and data never trip a type rule.
const code = (sql) => sql.replace(/--.*$/gm, '').replace(/\/\*[\s\S]*?\*\//g, '').replace(/'(?:[^']|'')*'/g, "''")

const rules = [
  [/\b(real|double\s+precision|float\d*)\b/i, 'float column; money is bigint minor units, rates numeric'],
  [/\btimestamp\b(?!\s*(?:\(\d+\)\s*)?with\s+time\s+zone)/i, 'timestamp without time zone; use timestamptz for instants, date for business dates'],
  [/\btenant\w*/i, 'tenant column or parameter; business data is tenant-unaware'],
]

// scan returns one message per broken rule in the .sql files of dir.
function scan(dir) {
  const errors = []
  for (const name of readdirSync(dir).filter((f) => f.endsWith('.sql')).sort()) {
    if (!NAME.test(name)) errors.push(`${name}: name is not <YYYYMMDDHHMMSS>_<module>_<description>.sql`)
    const lines = code(readFileSync(join(dir, name), 'utf8')).split('\n')
    for (const [re, msg] of rules) {
      const i = lines.findIndex((l) => re.test(l))
      if (i >= 0) errors.push(`${name}:${i + 1}: ${msg}`)
    }
  }
  return errors
}

const git = (cwd, ...args) => execFileSync('git', args, { cwd, encoding: 'utf8', stdio: ['ignore', 'pipe', 'pipe'] }).trim()

// changed lists migrations that exist at the merge base with base and differ in the working
// tree (committed or not). Migrations added on base since the branch point are not ours.
function changed(cwd, base) {
  const mergeBase = git(cwd, 'merge-base', 'HEAD', base)
  return git(cwd, 'diff', '--name-status', '--no-renames', mergeBase, '--', 'migrations/')
    .split('\n')
    .filter((l) => /^[MD]\t.*\.sql$/.test(l))
    .map((l) => `${l.slice(2)}: ${l[0] === 'M' ? 'edited' : 'deleted'} after it landed on ${base}; add a new migration instead`)
}

// misplaced lists migrations added since the merge base that sort before the newest one on
// base: a fresh database would run them earlier than an existing one does.
function misplaced(cwd, base) {
  const list = (ref) => git(cwd, 'ls-tree', '--name-only', ref, 'migrations/').split('\n').filter((f) => f.endsWith('.sql')).map((f) => f.slice('migrations/'.length))
  const newest = list(base).sort().at(-1) ?? ''
  const before = new Set([...list(git(cwd, 'merge-base', 'HEAD', base)), ...list(base)])
  return readdirSync(join(cwd, 'migrations'))
    .filter((f) => f.endsWith('.sql') && !before.has(f) && f <= newest)
    .sort()
    .map((f) => `migrations/${f}: sorts before ${newest} on ${base}; rename it to a later timestamp`)
}

// resolveBase picks the branch to compare with: MIGRATIONS_BASE when set (CI sets it and
// must not skip), else the first main found locally.
function resolveBase(cwd) {
  const wanted = process.env.MIGRATIONS_BASE
  for (const ref of wanted ? [wanted] : ['github/main', 'origin/main', 'main']) {
    try {
      git(cwd, 'rev-parse', '--verify', '--quiet', `${ref}^{commit}`)
      return ref
    } catch {
      // try the next candidate
    }
  }
  if (wanted) throw new Error(`check-migrations: MIGRATIONS_BASE ${wanted} is not a commit`)
  return null
}

// selfTest builds a throwaway repository with one migration on main, then edits and deletes
// migrations on a branch, adds one too early and one in place, moves main on, and expects
// exactly the wrong ones to be reported.
function selfTest() {
  const dir = mkdtempSync(join(tmpdir(), 'check-migrations-'))
  try {
    const g = (...a) => git(dir, '-c', 'user.name=t', '-c', 'user.email=t@t', ...a)
    mkdirSync(join(dir, 'migrations'))
    const f = (n, s) => writeFileSync(join(dir, 'migrations', n), s)
    f('20260101000000_a_one.sql', 'CREATE TABLE a.one (id bigint);\n')
    f('20260101000001_a_two.sql', 'CREATE TABLE a.two (id bigint);\n')
    g('init', '-q', '-b', 'main')
    g('add', '.')
    g('commit', '-q', '-m', 'base')
    g('checkout', '-q', '-b', 'work')
    f('20260101000000_a_one.sql', 'CREATE TABLE a.one (id bigint, x int);\n')
    rmSync(join(dir, 'migrations', '20260101000001_a_two.sql'))
    f('20260101000002_a_three.sql', 'CREATE TABLE a.three (id bigint);\n')
    f('20260101000004_a_five.sql', 'CREATE TABLE a.five (id bigint);\n')
    g('add', '.')
    g('commit', '-q', '-m', 'work')
    g('checkout', '-q', 'main')
    f('20260101000003_a_four.sql', 'CREATE TABLE a.four (id bigint);\n')
    g('add', '.')
    g('commit', '-q', '-m', 'main moves')
    g('checkout', '-q', 'work')
    const names = (errors) => errors.map((e) => e.replace(/:.*/, ''))
    return [...names(changed(dir, 'main')).map((n) => `${n}: changed`), ...names(misplaced(dir, 'main')).map((n) => `${n}: misplaced`)]
  } finally {
    rmSync(dir, { recursive: true, force: true })
  }
}

const root = new URL('..', import.meta.url).pathname
let failed = false
const report = (errs) => {
  for (const e of errs) console.error(`check-migrations: ${e}`)
  if (errs.length) failed = true
}

// The fixtures plant one violation per rule, so the check cannot rot into always passing.
const fixtures = join(root, 'scripts/migration-fixtures')
const want = JSON.parse(readFileSync(join(fixtures, 'expected.json'), 'utf8'))
const got = [...scan(join(fixtures, 'migrations')), ...selfTest()]
report([
  ...want.filter((w) => !got.includes(w)).map((m) => `fixture missed: ${m}`),
  ...got.filter((g) => !want.includes(g)).map((x) => `fixture unexpected: ${x}`),
])

report(scan(join(root, 'migrations')))
const base = resolveBase(root)
if (base) report([...changed(root, base), ...misplaced(root, base)])
else console.log('check-migrations: no main branch to compare with; skipped the checks against it')

if (failed) process.exit(1)
console.log(`check-migrations: ok, all ${want.length} planted violations reported`)
