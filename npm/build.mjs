// Builds the npm packages of a release from its archives.
//
//   node npm/build.mjs <version> <archives dir> <output dir>
//
// The archives are the .tar.gz files of the GitHub release. The output is one
// directory per package, ready for npm publish: a package per platform that
// holds the binary, and @oasdiff/oasdiff, which holds the launcher and lists
// the platform packages as optional dependencies.

import { execFileSync } from 'node:child_process'
import { chmodSync, copyFileSync, existsSync, mkdirSync, rmSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const [version, archivesDir, outDir] = process.argv.slice(2)
if (!version || !archivesDir || !outDir) {
  console.error('usage: node npm/build.mjs <version> <archives dir> <output dir>')
  process.exit(2)
}

const here = dirname(fileURLToPath(import.meta.url))

// The macOS archive holds one universal binary for both architectures.
const platforms = [
  { name: 'darwin', archive: 'darwin_all', os: 'darwin', cpu: ['arm64', 'x64'], binary: 'oasdiff' },
  { name: 'linux-arm64', archive: 'linux_arm64', os: 'linux', cpu: ['arm64'], binary: 'oasdiff' },
  { name: 'linux-x64', archive: 'linux_amd64', os: 'linux', cpu: ['x64'], binary: 'oasdiff' },
  { name: 'win32-arm64', archive: 'windows_arm64', os: 'win32', cpu: ['arm64'], binary: 'oasdiff.exe' },
  { name: 'win32-x64', archive: 'windows_amd64', os: 'win32', cpu: ['x64'], binary: 'oasdiff.exe' }
]

const common = {
  version,
  license: 'Apache-2.0',
  homepage: 'https://www.oasdiff.com',
  bugs: 'https://github.com/oasdiff/oasdiff/issues',
  // npm checks this against the repository that publishes the package
  repository: { type: 'git', url: 'git+https://github.com/oasdiff/oasdiff.git' }
}

function writePackage (dir, manifest) {
  writeFileSync(join(dir, 'package.json'), JSON.stringify({ ...manifest, ...common }, null, 2) + '\n')
  copyFileSync(join(here, '..', 'LICENSE'), join(dir, 'LICENSE'))
}

rmSync(outDir, { recursive: true, force: true })

const optionalDependencies = {}
for (const platform of platforms) {
  const name = `@oasdiff/oasdiff-${platform.name}`
  const dir = join(outDir, `oasdiff-${platform.name}`)
  const archive = join(archivesDir, `oasdiff_${version}_${platform.archive}.tar.gz`)
  if (!existsSync(archive)) {
    console.error(`missing archive: ${archive}`)
    process.exit(1)
  }

  mkdirSync(join(dir, 'bin'), { recursive: true })
  execFileSync('tar', ['-xzf', archive, '-C', join(dir, 'bin'), platform.binary])
  chmodSync(join(dir, 'bin', platform.binary), 0o755)

  writePackage(dir, {
    name,
    description: `The oasdiff binary for ${platform.os} (${platform.cpu.join(', ')}). Install @oasdiff/oasdiff, not this package.`,
    os: [platform.os],
    cpu: platform.cpu,
    files: ['bin']
  })
  writeFileSync(join(dir, 'README.md'), `# ${name}\n\nThe oasdiff binary for ${platform.os} (${platform.cpu.join(', ')}).\n\nThis package is installed by [@oasdiff/oasdiff](https://www.npmjs.com/package/@oasdiff/oasdiff). Install that one.\n`)
  optionalDependencies[name] = version
}

const mainDir = join(outDir, 'oasdiff')
mkdirSync(join(mainDir, 'bin'), { recursive: true })
copyFileSync(join(here, 'bin', 'oasdiff.js'), join(mainDir, 'bin', 'oasdiff.js'))
chmodSync(join(mainDir, 'bin', 'oasdiff.js'), 0o755)
copyFileSync(join(here, 'README.md'), join(mainDir, 'README.md'))
writePackage(mainDir, {
  name: '@oasdiff/oasdiff',
  description: 'Compare OpenAPI specs: breaking changes, changelog and diff.',
  keywords: ['openapi', 'swagger', 'diff', 'breaking-changes', 'changelog', 'api'],
  bin: { oasdiff: 'bin/oasdiff.js' },
  files: ['bin'],
  engines: { node: '>=18' },
  optionalDependencies
})

console.log(`built ${platforms.length + 1} packages for ${version} in ${outDir}`)
