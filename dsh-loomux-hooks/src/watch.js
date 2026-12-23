/**
 * The file watchers behind FileChanged and DirectoryAdded: which paths a
 * matcher names, and what changed at one of them. The harness's own
 * fs/observed event is no source for this — it reports what the agent's file
 * tools saw, reads included, and never a change from outside.
 */

/** A character that makes a matcher word a pattern instead of a path; a dot stays a dot. */
const PATTERN = /[\\^$*+?()[\]{}]/

/**
 * Split a matcher into the paths it names.
 *
 * @param {string} matcher the matcher of a FileChanged or DirectoryAdded entry
 * @returns {{ paths: string[], patterns: string[] }} the literal words, and the words that are patterns and cannot be watched
 */
export function watchWords(matcher) {
  const words = matcher.split('|').filter(word => word !== '')
  return {
    paths: words.filter(word => !PATTERN.test(word)),
    patterns: words.filter(word => PATTERN.test(word)),
  }
}

/**
 * List what stands at a target: the file itself, a directory's direct
 * entries, or nothing while the target is absent.
 *
 * @param {object} fs the harness filesystem service
 * @param {object} target the resolved target
 * @param {AbortSignal} signal
 * @returns {Promise<Map<string, { type: string, version: unknown }>>} by absolute path
 */
async function snapshot(fs, target, signal) {
  const found = new Map()
  const info = await fs.stat(target, signal)
  if (info === undefined) return found
  if (info.type !== 'directory') {
    found.set(fs.processPath(target), { type: info.type, version: info.version })
    return found
  }
  for (const child of await fs.listDir(target, signal)) {
    found.set(fs.processPath(child.target), { type: child.type, version: child.version })
  }
  return found
}

/**
 * Compare two snapshots.
 *
 * @param {Map<string, object>} before
 * @param {Map<string, object>} after
 * @returns {Array<{ path: string, type: string, event: 'add'|'change'|'unlink' }>}
 */
function changesBetween(before, after) {
  const changes = []
  before.forEach((old, path) => {
    if (!after.has(path)) changes.push({ path, type: old.type, event: 'unlink' })
  })
  after.forEach((now, path) => {
    const old = before.get(path)
    if (old === undefined) changes.push({ path, type: now.type, event: 'add' })
    else if (old.version !== now.version) changes.push({ path, type: now.type, event: 'change' })
  })
  return changes
}

/**
 * Watch one path until the signal aborts. The harness only says that
 * something changed, so every notice is answered with a fresh snapshot;
 * notices queue up, and one that finds nothing new reports nothing.
 *
 * @param {object} fs the harness filesystem service
 * @param {string} word the path as the matcher names it
 * @param {string} cwd the directory a relative path hangs under
 * @param {AbortSignal} signal ends the watch
 * @param {(change: { path: string, type: string, event: string }) => Promise<void>} onChange
 * @param {(error: Error) => void} onError
 * @returns {Promise<void>} resolves once the watch stands or could not be set up
 */
export async function watchPath(fs, word, cwd, signal, onChange, onError) {
  const fail = (error) => {
    if (!signal.aborted) onError(error)
  }
  try {
    const target = await fs.resolve(word, { cwd, signal })
    let before = await snapshot(fs, target, signal)
    const check = async () => {
      if (signal.aborted) return
      const after = await snapshot(fs, target, signal)
      const changes = changesBetween(before, after)
      before = after
      for (const change of changes) await onChange(change)
    }
    let tail = Promise.resolve()
    const close = await fs.watch(target, (error) => {
      if (error !== undefined) fail(error)
      else tail = tail.then(check).catch(fail)
    }, signal)
    const stop = () => {
      Promise.resolve(close()).catch(() => { /* the watch is over either way */ })
    }
    if (signal.aborted) stop()
    else signal.addEventListener('abort', stop, { once: true })
  } catch (error) {
    fail(error)
  }
}
