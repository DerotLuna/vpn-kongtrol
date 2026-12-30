// Kongtrol UI — a dropped package folder (.tblk / .visc) · v1.1.0 · 2026-12-27
//
// A drag&drop hands over directory entries, not Files: one webkitGetAsEntry()
// per item, and readEntries() answers at most 100 entries per call, so a
// folder is drained batch by batch until one comes back empty. Guards mirror
// the daemon's transport ceilings (ADR-0151/0152: at most 1,024 entries; the
// whole .visc upload at most 4 MiB, the whole .tblk upload at most 20 MiB,
// path metadata included). The daemon stays the authority — these only fail
// fast, before uploading anything, with a translated "what to do" line.
import { ApiError } from '../../api/client'
import type { Translate } from '../../api/errors'
import type { MessageKey } from '../../i18n/messages'

interface FileSystemEntryLike {
  isFile: boolean
  isDirectory: boolean
  name: string
}

interface FileSystemFileEntryLike extends FileSystemEntryLike {
  file: (success: (file: File) => void, failure: (error: unknown) => void) => void
}

interface FileSystemDirectoryEntryLike extends FileSystemEntryLike {
  createReader: () => {
    readEntries: (success: (entries: FileSystemEntryLike[]) => void, failure: (error: unknown) => void) => void
  }
}

export interface DroppedPackage {
  packageName: string
  files: { path: string; file: File }[]
}

const MIB = 1024 * 1024

/** Transport ceiling of each package kind (ADR-0152: .visc 4 MiB, ADR-0151: .tblk 20 MiB). */
const BYTE_LIMITS: { test: RegExp; bytes: number }[] = [
  { test: /\.visc$/i, bytes: 4 * MIB },
  { test: /\.tblk$/i, bytes: 20 * MIB },
]

/** Same entry ceiling as the daemon (ADR-0150/0151). */
export const MAX_PACKAGE_ENTRIES = 1024

/** Whole-upload transport ceiling of a package kind, in MiB; null when this client has none for it. */
export function packageMaxMB(packageName: string): number | null {
  const limit = BYTE_LIMITS.find((entry) => entry.test.test(packageName))
  return limit ? limit.bytes / MIB : null
}

const fail = (t: Translate, message: MessageKey, fix: MessageKey, vars?: Record<string, string | number>): ApiError =>
  new ApiError('server', 0, { error: t(message, vars), hint: t(fix, vars) })

/** What a folder walk may not exceed, and the (already translated) refusals. */
interface Limits {
  maxEntries: number
  maxBytes: number | null
  tooMany: () => Error
  tooBig: () => Error
}

async function readBatch(reader: ReturnType<FileSystemDirectoryEntryLike['createReader']>): Promise<FileSystemEntryLike[]> {
  return new Promise((resolve, reject) => reader.readEntries(resolve, reject))
}

async function walk(
  entry: FileSystemEntryLike,
  parent: string,
  files: DroppedPackage['files'],
  used: { entries: number; bytes: number },
  limits: Limits,
): Promise<void> {
  if (used.entries + 1 > limits.maxEntries) throw limits.tooMany()
  used.entries++
  const name = `${parent}${parent ? '/' : ''}${entry.name}`
  if (entry.isFile) {
    const file = await new Promise<File>((resolve, reject) => (entry as FileSystemFileEntryLike).file(resolve, reject))
    if (limits.maxBytes !== null && used.bytes + file.size > limits.maxBytes) throw limits.tooBig()
    used.bytes += file.size
    files.push({ path: name, file })
    return
  }
  if (!entry.isDirectory) return
  await drain(entry as FileSystemDirectoryEntryLike, name, files, used, limits)
}

/** Drains one directory reader batch by batch (the API answers at most 100 per call). */
async function drain(
  directory: FileSystemDirectoryEntryLike,
  parent: string,
  files: DroppedPackage['files'],
  used: { entries: number; bytes: number },
  limits: Limits,
): Promise<void> {
  const reader = directory.createReader()
  for (;;) {
    const batch = await readBatch(reader)
    if (batch.length === 0) return
    for (const child of batch) await walk(child, parent, files, used, limits)
  }
}

/**
 * Reads one dropped package folder into the entries the daemon's folder
 * upload wants; null when the drop held no directory (the caller then reads
 * the plain files). Anything else than exactly one folder is a refusal.
 */
export async function droppedPackage(transfer: DataTransfer, t: Translate): Promise<DroppedPackage | null> {
  const items = transfer.items ? Array.from(transfer.items) : []
  const entries = items.map((item) => {
    const get = (item as DataTransferItem & { webkitGetAsEntry?: () => FileSystemEntryLike | null }).webkitGetAsEntry
    return get?.call(item) ?? null
  }).filter((entry): entry is FileSystemEntryLike => entry !== null)
  const directories = entries.filter((entry) => entry.isDirectory)
  if (directories.length === 0) return null
  if (entries.length !== 1 || directories.length !== 1) throw fail(t, 'add.file.oneFolder', 'add.file.oneFolder.fix')
  const root = directories[0]!
  const maxMB = packageMaxMB(root.name)
  const files: DroppedPackage['files'] = []
  // The root is the package itself; the ceiling counts its entries, and its
  // name starts every path (like webkitRelativePath in the folder input).
  await drain(root as FileSystemDirectoryEntryLike, root.name, files, { entries: 0, bytes: 0 }, {
    maxEntries: MAX_PACKAGE_ENTRIES,
    maxBytes: maxMB === null ? null : maxMB * MIB,
    tooMany: () => fail(t, 'add.file.packageEntries', 'add.file.packageEntries.fix'),
    tooBig: () => fail(t, 'add.file.packageTooBig', 'add.file.packageTooBig.fix', { name: root.name, max: maxMB ?? 0 }),
  })
  return { packageName: root.name, files }
}
