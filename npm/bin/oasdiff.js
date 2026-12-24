#!/usr/bin/env node
'use strict'

// Runs the oasdiff binary that npm installed for this platform. The binary
// is in a package of its own per platform, which this package lists as an
// optional dependency, so that npm installs the one that fits and no script
// runs at install time.

const { spawnSync } = require('node:child_process')

const platformPackages = {
  'darwin-arm64': '@oasdiff/oasdiff-darwin',
  'darwin-x64': '@oasdiff/oasdiff-darwin',
  'linux-arm64': '@oasdiff/oasdiff-linux-arm64',
  'linux-x64': '@oasdiff/oasdiff-linux-x64',
  'win32-arm64': '@oasdiff/oasdiff-win32-arm64',
  'win32-x64': '@oasdiff/oasdiff-win32-x64'
}

const platform = `${process.platform}-${process.arch}`
const platformPackage = platformPackages[platform]
if (!platformPackage) {
  console.error(`oasdiff: no binary is published for ${platform}. See https://github.com/oasdiff/oasdiff/blob/main/docs/INSTALL.md for other ways to install.`)
  process.exit(1)
}

let binary
try {
  binary = require.resolve(`${platformPackage}/bin/oasdiff${process.platform === 'win32' ? '.exe' : ''}`)
} catch {
  console.error(`oasdiff: the package ${platformPackage} is not installed. npm installs it as an optional dependency of @oasdiff/oasdiff: install again without --omit=optional.`)
  process.exit(1)
}

const result = spawnSync(binary, process.argv.slice(2), { stdio: 'inherit' })
if (result.error) {
  console.error(`oasdiff: ${result.error.message}`)
  process.exit(1)
}
if (result.signal) {
  process.kill(process.pid, result.signal)
}
process.exit(result.status ?? 1)
