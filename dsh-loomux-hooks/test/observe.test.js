/**
 * Tests for the observing seams: session records, agent status, the end of a
 * session and the file watches, against a faked host.
 */

import assert from 'node:assert/strict'
import path from 'node:path'
import { setImmediate as settle } from 'node:timers/promises'
import test from 'node:test'

import { apply } from '../index.js'
import { watchWords } from '../src/watch.js'

const entry = (event, matcher = '.*') => ({ event, matcher, command: event, timeoutMs: undefined })

/** An agent whose session refuses a record while another one is being published, as the harness does. */
function fakeAgent(header = {}) {
  const session = {
    id: 'a1',
    header: { cwd: '/w', ...header },
    publishing: false,
    appends: [],
    append(type) {
      if (this.publishing) throw new Error('session append cannot reenter')
      this.appends.push(type)
    },
  }
  return { id: 'a1', session, steered: [], steer(message) { this.steered.push(message.content[0].text) } }
}

/** An in-memory filesystem service: paths map to a version, or to 'dir'. */
function fakeFs(files = {}) {
  const watches = []
  const at = (file) => files[file] === undefined
    ? undefined
    : { type: files[file] === 'dir' ? 'directory' : 'file', version: files[file] }
  return {
    files,
    watches,
    closed: 0,
    resolve: async (word, { cwd }) => ({ targetKey: path.posix.join(cwd, word) }),
    processPath: (target) => target.targetKey,
    stat: async (target) => at(target.targetKey),
    listDir: async (target) => Object.keys(files)
      .filter(file => path.posix.dirname(file) === target.targetKey)
      .map(file => ({ ...at(file), target: { targetKey: file } })),
    async watch(target, changed) {
      watches.push({ path: target.targetKey, changed })
      return async () => { this.closed++ }
    },
  }
}

function wire(entries, { fs, stdout = '', run } = {}) {
  const handlers = {}
  const calls = []
  const warnings = []
  let unload
  apply({
    logger: { warn: message => warnings.push(message) },
    get(service) {
      if (service !== 'fs') return undefined
      if (fs === 'broken') throw new Error('no such service')
      return fs
    },
    on(event, handler) { handlers[event] = handler },
    effect(fn) { unload = fn() },
  }, {}, {
    resolveConfig: () => ({ entries }),
    runHook: run ?? (async (_command, payload) => {
      calls.push(payload)
      return { exitCode: 0, stdout, stderr: '', timedOut: false }
    }),
  })
  /** Publish a session record the way the harness does: synchronously, inside the append. */
  const record = async (agent, type, data) => {
    agent.session.publishing = true
    handlers['session/event'](agent.session, { type, data })
    agent.session.publishing = false
    await settle()
  }
  return { handlers, calls, warnings, record, unload: () => unload() }
}

/** The fields of a payload that are its event's own. */
function own({ session_id, transcript_path, cwd, ...fields }) {
  return fields
}

test('a compaction runs PreCompact and PostCompact, and PreCompact steers', async () => {
  const agent = fakeAgent()
  const { handlers, calls, record } = wire([entry('PreCompact'), entry('PostCompact')], { stdout: 'keep the plan' })
  await handlers['agent/created']({ agent })
  await record(agent, 'compaction/start', { turn: null })
  await record(agent, 'compaction/end', { turn: null })
  await record(agent, 'compaction/start', { turn: 3 })
  await record(agent, 'compaction/end', { turn: 3, error: 'failed' })
  assert.deepEqual(calls.map(own), [
    { hook_event_name: 'PreCompact', trigger: 'manual' },
    { hook_event_name: 'PostCompact', trigger: 'manual' },
    { hook_event_name: 'PreCompact', trigger: 'auto' },
  ])
  assert.deepEqual(agent.steered, ['keep the plan', 'keep the plan'])
  // The audit landed: it did not run inside the append that published the record.
  assert.equal(agent.session.appends.length, 6)
})

test('a directory change names both directories and stays silent without one', async () => {
  const agent = fakeAgent()
  const { handlers, calls, record } = wire([entry('CwdChanged')])
  await handlers['agent/created']({ agent })
  await record(agent, 'working-directory/change', { cwd: '/w' })
  await record(agent, 'working-directory/change', { cwd: '/x' })
  await record(agent, 'working-directory/change', { cwd: '/y' })
  assert.deepEqual(calls.map(own), [
    { hook_event_name: 'CwdChanged', old_cwd: '/w', new_cwd: '/x' },
    { hook_event_name: 'CwdChanged', old_cwd: '/x', new_cwd: '/y' },
  ])
})

test('loaded instruction files run InstructionsLoaded, removed ones and other messages do not', async () => {
  const agent = fakeAgent()
  const { handlers, calls, record } = wire([entry('InstructionsLoaded')])
  await handlers['agent/created']({ agent })
  const source = { kind: 'agent-instructions', baseline: true, changes: [{ action: 'set', path: 'AGENTS.md' }, { action: 'remove', path: 'OLD.md' }] }
  await record(agent, 'user/message', { source })
  await record(agent, 'user/message', { source: { kind: 'agent-instructions', changes: [{ action: 'set', path: 'sub/AGENTS.md' }] } })
  await record(agent, 'user/message', { source: { kind: 'agent-instructions' } })
  await record(agent, 'user/message', { source: { kind: 'user' } })
  assert.deepEqual(calls.map(own), [
    { hook_event_name: 'InstructionsLoaded', file_path: 'AGENTS.md', load_reason: 'session_start' },
    { hook_event_name: 'InstructionsLoaded', file_path: 'sub/AGENTS.md', load_reason: 'nested_traversal' },
  ])
})

test('records of a session without a live agent run nothing', async () => {
  const { calls, record } = wire([entry('PreCompact')])
  await record(fakeAgent(), 'compaction/start', { turn: null })
  assert.equal(calls.length, 0)
})

test('a hook runner that rejects is logged, never thrown into the session', async () => {
  const agent = fakeAgent()
  const { handlers, warnings, record } = wire([entry('PreCompact')], { run: async () => { throw new Error('runner broke') } })
  await handlers['agent/created']({ agent })
  await record(agent, 'compaction/start', { turn: null })
  assert.deepEqual(warnings, ['[dsh-loomux-hooks] runner broke'])
})

test('TeammateIdle runs for an idle subagent only', async () => {
  const { handlers, calls } = wire([entry('TeammateIdle')])
  const child = fakeAgent({ origin: 'subagent' })
  await handlers['agent/status']({ agent: child, status: 'running' })
  await handlers['agent/status']({ agent: fakeAgent(), status: 'idle' })
  assert.equal(calls.length, 0)
  await handlers['agent/status']({ agent: child, status: 'idle' })
  assert.deepEqual(calls.map(own), [{ hook_event_name: 'TeammateIdle', teammate_name: 'a1' }])
})

test('a failed tool call runs PostToolUseFailure beside PostToolUse', async () => {
  const { handlers, calls } = wire([entry('PostToolUseFailure'), entry('PostToolUse')])
  const exec = { agent: fakeAgent(), name: 'write', arguments: { a: 1 }, callId: 'c1' }
  const next = async () => 'passed'
  assert.equal(await handlers['tools/post-execute'](exec, { isError: false, content: [] }, next), 'passed')
  assert.deepEqual(calls.map(c => c.hook_event_name), ['PostToolUse'])
  await handlers['tools/post-execute'](exec, { isError: true, content: [{ type: 'text', text: 'boom' }] }, next)
  assert.deepEqual(own(calls[1]), {
    hook_event_name: 'PostToolUseFailure', tool_name: 'write', tool_input: { a: 1 }, tool_use_id: 'c1', error: 'boom', is_interrupt: false,
  })
  assert.equal(calls[2].hook_event_name, 'PostToolUse')
})

test('SessionEnd runs before the watches close, and never for a subagent', async () => {
  const fs = fakeFs({ '/w/a.txt': 1 })
  const closedAtRun = []
  const { handlers } = wire([entry('SessionEnd'), entry('FileChanged', 'a.txt')], {
    fs,
    run: async () => {
      closedAtRun.push(fs.closed)
      return { exitCode: 0, stdout: '', stderr: '', timedOut: false }
    },
  })
  const agent = fakeAgent()
  await handlers['agent/created']({ agent })
  await settle()
  await handlers['agent/disposed']({ agent })
  assert.deepEqual(closedAtRun, [0])
  assert.equal(fs.closed, 1)
  const child = fakeAgent({ origin: 'subagent' })
  await handlers['agent/created']({ agent: child })
  await settle()
  await handlers['agent/disposed']({ agent: child })
  assert.equal(closedAtRun.length, 1)
  assert.equal(fs.watches.length, 1, 'a subagent watches nothing')
})

test('a watched file reports change, removal and return, and its hook steers', async () => {
  const fs = fakeFs({ '/w/a.txt': 1 })
  const agent = fakeAgent()
  const { handlers, calls } = wire([entry('FileChanged', 'a.txt|sub/b.txt')], { fs, stdout: 'look' })
  await handlers['agent/created']({ agent })
  await settle()
  assert.deepEqual(fs.watches.map(w => w.path), ['/w/a.txt', '/w/sub/b.txt'])
  const change = async (version) => {
    if (version === undefined) delete fs.files['/w/a.txt']
    else fs.files['/w/a.txt'] = version
    fs.watches[0].changed()
    await settle()
  }
  await change(2)
  await change(2) // a notice without a change
  await change(undefined)
  await change(3)
  assert.deepEqual(calls.map(own), ['change', 'unlink', 'add'].map(event => ({ hook_event_name: 'FileChanged', file_path: '/w/a.txt', event })))
  assert.deepEqual(agent.steered, ['look', 'look', 'look'])
})

test('a watched directory reports new directories and changed files to their own events', async () => {
  const fs = fakeFs({ '/w/d': 'dir' })
  const { handlers, calls } = wire([entry('FileChanged', 'd'), entry('DirectoryAdded', 'd')], { fs })
  await handlers['agent/created']({ agent: fakeAgent() })
  await settle()
  Object.assign(fs.files, { '/w/d/new': 'dir', '/w/d/f.txt': 1 })
  for (const watch of fs.watches) {
    watch.changed()
    await settle()
  }
  assert.deepEqual(calls.map(own), [
    { hook_event_name: 'FileChanged', file_path: '/w/d/f.txt', event: 'add' },
    { hook_event_name: 'DirectoryAdded', directory_path: '/w/d/new' },
  ])
})

test('a pattern names no path: it warns, watches nothing, and the paths beside it are watched', async () => {
  const fs = fakeFs()
  const { handlers, warnings } = wire([entry('FileChanged'), entry('FileChanged', '.*\\.md|a.txt')], { fs })
  await handlers['agent/created']({ agent: fakeAgent() })
  await settle()
  assert.equal(warnings.length, 2)
  assert.match(warnings[0], /FileChanged matcher "\.\*".*not watched/)
  assert.deepEqual(fs.watches.map(w => w.path), ['/w/a.txt'])
  assert.deepEqual(watchWords('a||.env'), { paths: ['a', '.env'], patterns: [] })
})

test('a harness without a filesystem service says so and runs on', async () => {
  for (const fs of [undefined, 'broken']) {
    const { handlers, warnings, calls } = wire([entry('FileChanged', 'a.txt'), entry('SessionStart')], { fs })
    await handlers['agent/created']({ agent: fakeAgent() })
    assert.match(warnings[0], /no filesystem service/)
    assert.equal(calls.length, 1)
  }
})

test('watch errors are logged, and those of an ended session are not', async () => {
  const fs = fakeFs()
  const { handlers, warnings } = wire([entry('FileChanged', 'a.txt')], { fs })
  const agent = fakeAgent()
  await handlers['agent/created']({ agent })
  await settle()
  fs.watches[0].changed(new Error('lost'))
  fs.stat = async () => { throw new Error('denied') }
  fs.watches[0].changed()
  await settle()
  assert.deepEqual(warnings.map(w => w.split(': ').at(-1)), ['lost', 'denied'])
  await handlers['agent/disposed']({ agent })
  fs.watches[0].changed(new Error('late'))
  fs.watches[0].changed()
  await settle()
  assert.equal(warnings.length, 2)
})

test('a watch that cannot be set up is logged and the session runs on', async () => {
  const fs = fakeFs()
  fs.watch = async () => { throw new Error('unsupported') }
  const { handlers, warnings } = wire([entry('FileChanged', 'a.txt')], { fs })
  await handlers['agent/created']({ agent: fakeAgent() })
  await settle()
  assert.deepEqual(warnings, ['[dsh-loomux-hooks] FileChanged watch on a.txt: unsupported'])
})

test('a session that ends while its watch is set up leaves no watch behind', async () => {
  const fs = fakeFs()
  let ready
  fs.watch = () => new Promise(resolve => { ready = resolve })
  const { handlers, unload } = wire([entry('FileChanged', 'a.txt')], { fs })
  await handlers['agent/created']({ agent: fakeAgent() })
  await settle()
  unload()
  let closed = false
  ready(async () => {
    closed = true
    throw new Error('closing failed')
  })
  await settle()
  assert.equal(closed, true)
})
