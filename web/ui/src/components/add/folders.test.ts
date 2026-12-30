// Kongtrol UI tests — a dropped package folder (ADR-0151/0152): the directory
// reader is drained batch by batch (the API answers at most 100 per call) and
// the client-side ceilings (1,024 entries; .visc 4 MiB, .tblk 20 MiB) fail
// fast, before anything is uploaded, with the translated refusal.
import { describe, expect, it } from 'vitest'
import { MAX_PACKAGE_ENTRIES, droppedPackage, packageMaxMB } from './folders'
import { format, messages, type MessageKey } from '../../i18n/messages'

const t = (key: MessageKey, vars?: Record<string, string | number>) => format(messages.en[key], vars)

interface EntryLike {
  isFile: boolean
  isDirectory: boolean
  name: string
  reads?: number
}

/** A File whose reported size is whatever the test needs (the walk only reads .size). */
function fileOf(name: string, size: number): File {
  const file = new File([''], name)
  Object.defineProperty(file, 'size', { value: size })
  return file
}

function fileEntry(name: string, file: File): EntryLike {
  return { isFile: true, isDirectory: false, name, file: (success: (f: File) => void) => success(file) } as EntryLike
}

/** A directory whose reader answers at most 100 entries per call, like the real API. */
function dirEntry(name: string, children: EntryLike[]): EntryLike {
  let at = 0
  let reads = 0
  return {
    isFile: false,
    isDirectory: true,
    name,
    get reads() {
      return reads
    },
    createReader: () => ({
      readEntries: (success: (entries: EntryLike[]) => void) => {
        reads++
        const batch = children.slice(at, at + 100)
        at += batch.length
        success(batch)
      },
    }),
  } as EntryLike
}

const dropOf = (items: unknown[]) => ({ items } as unknown as DataTransfer)
const oneFolder = (entry: EntryLike) => dropOf([{ webkitGetAsEntry: () => entry }])

const conf = (n: number) => fileEntry(`${n}.conf`, fileOf(`${n}.conf`, 10))

describe('a dropped package folder drains the whole directory', () => {
  it('reads past the first 100-entry batch: 350 files in two nested folders, with their paths', async () => {
    const a = dirEntry('sub-a', Array.from({ length: 175 }, (_, i) => conf(i)))
    const b = dirEntry('sub-b', Array.from({ length: 175 }, (_, i) => conf(1000 + i)))
    const root = dirEntry('pack.tblk', [a, b])
    const pack = await droppedPackage(dropOf([{ webkitGetAsEntry: () => root }]), t)
    expect(pack).not.toBeNull()
    expect(pack!.packageName).toBe('pack.tblk')
    expect(pack!.files).toHaveLength(350)
    // Both batches of each folder were drained (100 + 75, then the empty one).
    expect(a.reads).toBe(3)
    expect(b.reads).toBe(3)
    const paths = pack!.files.map((f) => f.path)
    expect(paths[0]).toBe('pack.tblk/sub-a/0.conf')
    expect(paths).toContain('pack.tblk/sub-a/174.conf')
    expect(paths).toContain('pack.tblk/sub-b/1000.conf')
    expect(paths[paths.length - 1]).toBe('pack.tblk/sub-b/1174.conf')
  })

  it('accepts exactly 1,024 entries', async () => {
    const root = dirEntry('pack.tblk', Array.from({ length: MAX_PACKAGE_ENTRIES }, (_, i) => conf(i)))
    const pack = await droppedPackage(oneFolder(root), t)
    expect(pack!.files).toHaveLength(MAX_PACKAGE_ENTRIES)
    expect(MAX_PACKAGE_ENTRIES).toBe(1024)
  })
})

describe('the ceilings fail fast, with the translated refusal', () => {
  it('refuses 1,025 entries before returning a package', async () => {
    const root = dirEntry('pack.tblk', Array.from({ length: MAX_PACKAGE_ENTRIES + 1 }, (_, i) => conf(i)))
    await expect(droppedPackage(oneFolder(root), t)).rejects.toThrow('The package has too many files: the limit is 1,024.')
  })

  it('refuses a .visc over 4 MiB, and accepts exactly 4 MiB', async () => {
    const big = dirEntry('bundle.visc', [
      fileEntry('config.conf', fileOf('config.conf', 3 * 1024 * 1024)),
      fileEntry('ca.crt', fileOf('ca.crt', 2 * 1024 * 1024)),
    ])
    await expect(droppedPackage(oneFolder(big), t)).rejects.toThrow('The folder “bundle.visc” weighs more than 4 MB: too much to review here.')
    const exact = dirEntry('bundle.visc', [
      fileEntry('config.conf', fileOf('config.conf', 3 * 1024 * 1024)),
      fileEntry('ca.crt', fileOf('ca.crt', 1024 * 1024)),
    ])
    const pack = await droppedPackage(oneFolder(exact), t)
    expect(pack!.files).toHaveLength(2)
  })

  it('refuses a .tblk over 20 MiB, and accepts exactly 20 MiB', async () => {
    const files = Array.from({ length: 3 }, (_, i) => fileEntry(`${i}.conf`, fileOf(`${i}.conf`, 8 * 1024 * 1024)))
    await expect(droppedPackage(oneFolder(dirEntry('big.tblk', files)), t)).rejects.toThrow('The folder “big.tblk” weighs more than 20 MB: too much to review here.')
    const exact = [fileEntry('a.conf', fileOf('a.conf', 10 * 1024 * 1024)), fileEntry('b.conf', fileOf('b.conf', 10 * 1024 * 1024))]
    const pack = await droppedPackage(oneFolder(dirEntry('big.tblk', exact)), t)
    expect(pack!.files).toHaveLength(2)
  })

  it('has no byte ceiling for a folder that is not a package kind', () => {
    expect(packageMaxMB('bundle.visc')).toBe(4)
    expect(packageMaxMB('pack.tblk')).toBe(20)
    expect(packageMaxMB('notes')).toBeNull()
  })
})

describe('only one package folder is a package drop', () => {
  it('a plain file drop is not a package (null, the caller reads the files)', async () => {
    const pack = await droppedPackage(oneFolder(fileEntry('a.conf', fileOf('a.conf', 1))), t)
    expect(pack).toBeNull()
  })

  it('several dropped items refuse with the one-folder line', async () => {
    const drop = dropOf([
      { webkitGetAsEntry: () => dirEntry('a.tblk', []) },
      { webkitGetAsEntry: () => dirEntry('b.tblk', []) },
    ])
    await expect(droppedPackage(drop, t)).rejects.toThrow('Drop one package folder at a time (.tblk or .visc).')
  })

  it('a drop without webkitGetAsEntry is not a package', async () => {
    const pack = await droppedPackage(dropOf([{}]), t)
    expect(pack).toBeNull()
  })
})
