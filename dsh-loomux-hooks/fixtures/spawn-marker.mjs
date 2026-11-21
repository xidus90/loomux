// A hook that leaves a grandchild behind: run as `spawn-marker.mjs hook <marker>`,
// it starts itself as `grandchild`, which appends to <marker> every 50 ms with
// the hook's stdio inherited, far beyond any test timeout.
import { spawn } from 'node:child_process'
import fs from 'node:fs'

const [role, marker] = process.argv.slice(2)

if (role === 'grandchild') {
  fs.writeFileSync(marker, 'x')
  setInterval(() => fs.appendFileSync(marker, 'x'), 50)
  setTimeout(() => process.exit(0), 30000)
} else {
  spawn(process.execPath, [import.meta.filename, 'grandchild', marker], { stdio: 'inherit' })
  setTimeout(() => process.exit(0), 15000)
}
