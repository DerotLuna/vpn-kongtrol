// Kongtrol UI — Perfiles + Grupos: daemon resources and changes · v1.7.0 · 2026-11-25
//
// The only place /profiles and /profiles/groups talk to the daemon (ADR-0038
// "pages only compose hooks + kit"). Profile and group CRUD write
// kongtrol.yaml + the OS keychain; the daemon applies them live (ADR-0053)
// and answers `restart_required: true` only when a restart is still needed
// (setup mode), so this module also owns the restart flow the banner and
// first run use.
//
// Cache keys live here, not in keys.ts, so parallel phase-2 work never edits
// the same file; they are plain resource names, so another page reading
// ['vpns'] (e.g. /security's override table) shares the same entry.
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useMemo } from 'react'
import { ApiError, http } from '../api/client'
import type { Group } from '../api/types'
import { keys } from './keys'
import { useOptimisticMutation } from './optimistic'
import { createStore, useStore } from './store'

// ── Types (mirrors of internal/api JSON; source named above each) ─────────

/** The adapter types (`oneof` in internal/config/schema.go). */
export type AdapterType =
  | 'openvpn'
  | 'wireguard'
  | 'protonvpn'
  | 'nordvpn'
  | 'surfshark'
  | 'mullvad'
  | 'pia'
  | 'expressvpn'
  | 'windscribe'
  | 'cyberghost'
  | 'forticlient'
  | 'ciscoanyconnect'
  | 'globalprotect'
  | 'tailscale'
  | 'cloudflarewarp'

export type KillSwitchOverride = 'inherit' | 'on' | 'off'

/** internal/api/handlers_vpn.go `vpnDTO` (GET /api/v1/vpns). Credentials are never sent back. */
export interface VPNProfile {
  name: string
  type: AdapterType
  host?: string
  port?: number
  server?: string
  protocol?: string
  config?: string
  priority: number
  on_tunnel_down?: 'allow' | 'block' | 'connect'
  failover: string[] | null
  auth_method?: string
  cert?: string
  key?: string
  username?: string
  has_username_credential: boolean
  has_password_credential: boolean
  kill_switch_override: KillSwitchOverride
  auto_connect: boolean
  country?: string
  city?: string
  group?: string
  interface?: string
  wait_timeout?: string
  app_path?: string
  app_route_mode?: '' | 'prefer_destinations' | 'all'
  app_route_supported?: boolean
  /** Whose account issued a direct profile's file ("protonvpn"); absent when unknown (ADR-0103/0104). */
  provider?: string
}

/** handlers_vpn.go `vpnProfileReq`: absent = keep (update), "" = clear. */
export type ProfileRequest = Partial<{
  name: string
  type: AdapterType
  host: string
  server: string
  protocol: string
  config: string
  priority: number
  on_tunnel_down?: 'allow' | 'block' | 'connect'
  failover: string[]
  auth_method: string
  cert: string
  key: string
  username: string
  password: string
  auto_connect: boolean
  country: string
  city: string
  group: string
  interface: string
  wait_timeout: string
  app_path: string
  app_route_mode?: '' | 'prefer_destinations' | 'all'
}>

/** Create / update / rename / delete answer (handlers_vpn.go). */
export interface ProfileChangeResult {
  status: 'created' | 'updated' | 'renamed' | 'deleted'
  profile: string
  /** The old name, when status is "renamed". */
  previous?: string
  restart_required?: boolean
  /** PUT ?reconnect=true: the daemon reconnected the tunnel with the new settings. */
  reconnected?: boolean
  /** An older daemon saved but did not reconnect: offer "Reconectar". */
  reconnect_required?: boolean
  /** The reconnect was tried and failed (the settings are saved). */
  reconnect_error?: string
}

export interface DefaultEgressStatus {
  enabled: boolean
  compatible: boolean
  reason?: 'unsupported_platform' | 'unsupported_profile' | 'config_unavailable' | 'invalid_config'
    | 'unsupported_options' | 'peer_count' | 'missing_endpoint' | 'missing_addresses' | 'missing_defaults' | 'missing_dns'
}

/** POST /api/v1/vpns/import body (handlers_vpn_import.go importReq). */
export interface ImportRequest {
  name: string
  type: 'wireguard' | 'openvpn'
  /** The file the user picked; or `path` for a file on this machine. */
  content_base64?: string
  overwrite?: boolean
  /** Absolute path instead of content; with `elevate`, a root-only file is read after the OS permission window (ADR-0058). */
  path?: string
  elevate?: boolean
  /** Certificates and keys added by hand, matched to the .ovpn's references by base name (ADR-0105). */
  files?: { name: string; content_base64: string }[]
  /** The dropped file's own name: without a path the daemon looks for its identical original (ADR-0112). */
  file_name?: string
  /** Folder picked with "Elegir la carpeta donde están": the .ovpn's files are read there (ADR-0112). */
  ref_dir?: string
  /** Check only: the daemon runs the whole import and stores nothing (ADR-0118). Set by `checkFile`. */
  check?: boolean
}

/** POST /api/v1/vpns/import with `check: true` answer (200, ADR-0118): what an import would do; refusals come as errors. */
export interface ImportCheckResult {
  status: 'checked'
  type: 'wireguard' | 'openvpn'
  /** The file name it would be stored as, and whether one of that name is already imported (the import then asks to replace). */
  file: string
  exists: boolean
  /** Referenced files that would go inside the stored .ovpn. */
  included: string[]
  missing: string[]
  /** The .ovpn has `auth-user-pass`: the profile needs a username and password. */
  needs_credentials: boolean
  found_in?: string
  provider?: string
  hint?: string
  hint_key?: string
}

/** POST /api/v1/vpns/import answer (201). */
export interface ImportResult {
  status: 'imported'
  path: string
  type: 'wireguard' | 'openvpn'
  overwritten: boolean
  /** Provider whose account issued the file (ADR-0103); only `protonvpn` today. */
  provider?: string
  /** Server-translated line for that provider, and its i18n key. */
  hint?: string
  hint_key?: string
  /** Referenced files put inside the stored .ovpn (ADR-0105). */
  included?: string[]
  /** Folder of the dropped file's identical original, where they were read (ADR-0112). */
  found_in?: string
}

export interface ContainerCandidate {
  id: string
  path: string
  name: string
  type: 'wireguard' | 'openvpn'
  size: number
}

export interface ContainerBatchItem {
  id: string
  path: string
  name: string
  type: 'wireguard' | 'openvpn'
  stored_path?: string
  file?: string
  exists: boolean
  overwritten?: boolean
  included: string[]
  missing: string[]
  needs_credentials: boolean
  provider?: string
  ok: boolean
  error?: string
  error_key?: string
  hint?: string
}

export interface ContainerUploadResult {
  session_id: string
  candidates: ContainerCandidate[]
  note: boolean
}

export interface ContainerBatchResult {
  status: 'checked' | 'imported'
  results: ContainerBatchItem[]
  note: boolean
}

export interface ContainerSelection {
  session_id: string
  select: string[]
  names: Record<string, string>
  overwrite?: boolean
}

export type ContainerUpload =
  | { archive: Blob }
  | { path: string }
  | { packageName: string; files: { path: string; file: File }[] }

/** POST /api/v1/vpns/import/pick-folder answer: the folder picked, or cancelled (ADR-0112). */
export type PickFolderResult = { cancelled: true } | { cancelled?: false; path: string; name: string }

/** POST /api/v1/vpns/import/pick answer: the file picked in the OS's own dialog, or cancelled (ADR-0105). */
export type PickResult =
  | { cancelled: true }
  | { cancelled?: false; path: string; name: string; type: 'wireguard' | 'openvpn'; content_base64: string; container?: false; qr?: false }
  | { cancelled?: false; path: string; name: string; container: true }
  | { cancelled?: false; path: string; name: string; qr: true }

/** internal/api/handlers_setup.go `SetupStatus`. */
export interface SetupStatus {
  setup_mode: boolean
  needs_setup: boolean
  restart_pending: boolean
  config_path: string
}

/** internal/api/handlers_detect.go `DetectedClient`. */
export interface DetectedClient {
  label: string
  adapter_type: string
  path: string
  /** Its tunnel is up right now; null = Kongtrol cannot tell for this client (ADR-0053). */
  active?: boolean | null
  /** The tunnel interface while active. */
  interface?: string
}

/** POST /api/v1/groups/{name}/connect (handlers_groups.go). */
export interface GroupConnectResult {
  status: 'connecting'
  group: string
  started: string[]
  already_connected: string[]
}

/** POST /api/v1/groups/{name}/reload: 202, or 409 with missing_profiles. */
export interface GroupReloadResult {
  status: 'restarting' | 'restart_required'
  group: string
  restarted?: string[] | null
  skipped?: string[] | null
  missing_profiles?: string[]
}

// ── API calls ─────────────────────────────────────────────────────────────

const enc = encodeURIComponent

export const profilesApi = {
  list: () => http.get<VPNProfile[] | null>('/api/v1/vpns').then((l) => l ?? []),
  create: (body: ProfileRequest) => http.post<ProfileChangeResult>('/api/v1/vpns', body),
  /** reconnect: a connected tunnel is reconnected with the new settings (only that VPN cuts briefly). */
  update: (name: string, body: ProfileRequest, reconnect = false) =>
    http.put<ProfileChangeResult>(`/api/v1/vpns/${enc(name)}${reconnect ? '?reconnect=true' : ''}`, body),
  remove: (name: string) => http.delete<ProfileChangeResult>(`/api/v1/vpns/${enc(name)}`),
  /** Validated like the privileged helper does; 409 api.err.import_exists unless overwrite. */
  importFile: (body: ImportRequest) => http.post<ImportResult>('/api/v1/vpns/import', body),
  /** The same import, stored nowhere (ADR-0118): the answer says what saving would do. */
  checkFile: (body: ImportRequest, signal?: AbortSignal) =>
    http.post<ImportCheckResult>('/api/v1/vpns/import', { ...body, check: true }, signal ? { signal } : {}),
  checkQR: (body: { image?: Blob | undefined; path?: string | undefined; name: string }, signal?: AbortSignal) => {
    const query = `?check=true&name=${encodeURIComponent(body.name)}`
    return body.image
      ? http.postRaw<ImportCheckResult>(`/api/v1/vpns/import/qr${query}`, body.image, 'application/octet-stream', signal ? { signal } : {})
      : http.post<ImportCheckResult>(`/api/v1/vpns/import/qr`, { path: body.path, name: body.name, check: true }, signal ? { signal } : {})
  },
  importQR: (body: { image?: Blob | undefined; path?: string | undefined; name: string; overwrite?: boolean }) => {
    const query = `?name=${encodeURIComponent(body.name)}${body.overwrite ? '&overwrite=true' : ''}`
    return body.image
      ? http.postRaw<ImportResult>(`/api/v1/vpns/import/qr${query}`, body.image, 'application/octet-stream')
      : http.post<ImportResult>('/api/v1/vpns/import/qr', body)
  },
  uploadContainer: (upload: ContainerUpload, signal?: AbortSignal) => {
    if ('archive' in upload) {
      return http.postRaw<ContainerUploadResult>('/api/v1/vpns/import/container', upload.archive, 'application/zip', signal ? { signal } : {})
    }
    if ('path' in upload) {
      return http.post<ContainerUploadResult>('/api/v1/vpns/import/container', { path: upload.path }, signal ? { signal } : {})
    }
    const form = new FormData()
    form.set('package_name', upload.packageName)
    form.set('paths', JSON.stringify(upload.files.map((entry) => entry.path)))
    for (const entry of upload.files) form.append('files', entry.file)
    return http.postRaw<ContainerUploadResult>('/api/v1/vpns/import/container', form, undefined, signal ? { signal } : {})
  },
  checkContainer: (body: ContainerSelection, signal?: AbortSignal) =>
    http.post<ContainerBatchResult>('/api/v1/vpns/import/container/check', body, signal ? { signal } : {}),
  saveContainer: (body: ContainerSelection) => http.post<ContainerBatchResult>('/api/v1/vpns/import/container/save', body),
  cancelContainer: (id: string) => http.delete<unknown>(`/api/v1/vpns/import/container/${encodeURIComponent(id)}`),
  /** Whether the daemon can open the OS's own "Open file" dialog; an older daemon (404) cannot. */
  pickAvailable: () =>
    http.get<{ available: boolean }>('/api/v1/vpns/import/pick').then(
      (r) => r.available,
      (err: unknown) => {
        if (err instanceof ApiError && err.status === 404) return false
        throw err
      },
    ),
  /** Opens the OS's own "Open file" dialog; answers when the user picks or closes it. */
  pickFile: (signal?: AbortSignal) => http.post<PickResult>('/api/v1/vpns/import/pick', undefined, signal ? { signal } : {}),
  /** Opens the same dialog in folder mode ("Elegir la carpeta donde están", ADR-0112). */
  pickFolder: (signal?: AbortSignal) => http.post<PickFolderResult>('/api/v1/vpns/import/pick-folder', undefined, signal ? { signal } : {}),
  setup: () => http.get<SetupStatus>('/api/v1/setup'),
  /** Older daemons have no detect endpoint: a 404 means "nothing to suggest". */
  detect: () =>
    http.get<DetectedClient[] | null>('/api/v1/vpns/detect').then(
      (l) => l ?? [],
      (err: unknown) => {
        if (err instanceof ApiError && err.status === 404) return []
        throw err
      },
    ),
  restart: () => http.post<{ status: string }>('/api/v1/restart'),
  groups: () => http.get<Group[] | null>('/api/v1/groups').then((l) => l ?? []),
  createGroup: (name: string, profiles: string[]) => http.post<unknown>('/api/v1/groups', { name, profiles }),
  updateGroup: (name: string, profiles: string[]) =>
    http.put<unknown>(`/api/v1/groups/${enc(name)}`, { name, profiles }),
  removeGroup: (name: string) => http.delete<unknown>(`/api/v1/groups/${enc(name)}`),
  connectGroup: (name: string) => http.post<GroupConnectResult>(`/api/v1/groups/${enc(name)}/connect`),
  disconnectGroup: (name: string) => http.post<unknown>(`/api/v1/groups/${enc(name)}/disconnect`),
  /** A 409 restart_required is an answer (which profiles need a restart), not a failure. */
  reloadGroup: async (name: string): Promise<GroupReloadResult> => {
    try {
      return await http.post<GroupReloadResult>(`/api/v1/groups/${enc(name)}/reload`)
    } catch (err) {
      if (err instanceof ApiError && err.status === 409 && err.body.status === 'restart_required') {
        return err.body as unknown as GroupReloadResult
      }
      throw err
    }
  },
}

export const profileKeys = {
  vpns: ['vpns'] as const,
  setup: ['setup'] as const,
  detect: ['vpns', 'detect'] as const,
  pick: ['vpns', 'import', 'pick'] as const,
} as const

// ── Reads ─────────────────────────────────────────────────────────────────

/** Loaded once per page view and after each change; no polling (parity: legacy loads once). */
export function useProfilesQuery() {
  return useQuery({ queryKey: profileKeys.vpns, queryFn: profilesApi.list, staleTime: 30_000 })
}

/** Each profile's own priority, for the Reglas page (ADR-0108); 0 or absent = by position. */
export function useProfilePriorities(): ReadonlyMap<string, number> {
  const { data } = useProfilesQuery()
  return useMemo(() => new Map((data ?? []).filter((p) => p.priority > 0).map((p) => [p.name, p.priority])), [data])
}

/** Profiles that route program (app:) rules: Linux WireGuard with app_route_mode (ADR-0111, ADR-0113). */
export function useAppRoutedProfiles(): ReadonlySet<string> {
  const { data } = useProfilesQuery()
  return useMemo(() => new Set((data ?? []).filter((p) => p.app_route_mode && p.app_route_supported).map((p) => p.name)), [data])
}

export function useSetupQuery() {
  return useQuery({ queryKey: profileKeys.setup, queryFn: profilesApi.setup, staleTime: 30_000 })
}

/** Installed VPN clients; scanning the disk is slow-ish, so once per page view. */
export function useDetectedClients(enabled = true) {
  return useQuery({
    queryKey: profileKeys.detect,
    queryFn: profilesApi.detect,
    staleTime: Infinity,
    retry: false,
    enabled,
  })
}

/** Groups share keys.groups with Inicio's quick launch. */
export function useGroupsList() {
  return useQuery({ queryKey: keys.groups, queryFn: profilesApi.groups })
}

// ── Restart pending (any profile change until the daemon restarts) ───────

const pending = createStore(false)

export function useRestartPending(): boolean {
  const local = useStore(pending)
  const setup = useSetupQuery().data
  return local || !!setup?.restart_pending
}

export function markRestartPending(): void {
  pending.set(true)
}

// ── Profile changes ───────────────────────────────────────────────────────

export interface SaveProfileVars {
  /** Profile being edited; undefined = create. */
  original?: string | undefined
  body: ProfileRequest
  /** Editing a connected profile: reconnect it with the new settings. */
  reconnect?: boolean
}

export function useSaveProfile() {
  const client = useQueryClient()
  return useMutation<ProfileChangeResult, unknown, SaveProfileVars>({
    mutationFn: ({ original, body, reconnect }) =>
      original ? profilesApi.update(original, body, reconnect) : profilesApi.create(body),
    onSuccess: (res) => {
      if (res?.restart_required !== false) markRestartPending()
      // A rename also rewrote policies, groups, schedules, expected IPs and
      // favorites (ADR-0042): every page re-reads its resource.
      if (res?.status === 'renamed') void client.invalidateQueries()
    },
    onSettled: () => {
      void client.invalidateQueries({ queryKey: profileKeys.vpns })
      void client.invalidateQueries({ queryKey: profileKeys.setup })
    },
  })
}

export function useProfileDefaultEgress(name: string) {
  const client = useQueryClient()
  const path = `/api/v1/vpns/${encodeURIComponent(name)}/default-egress`
  const queryKey = [...profileKeys.vpns, name, 'default-egress']
  const query = useQuery({ queryKey, queryFn: () => http.get<DefaultEgressStatus>(path) })
  const change = useOptimisticMutation<boolean, DefaultEgressStatus, DefaultEgressStatus>({
    queryKey,
    mutationFn: async (enabled) => {
      const status = await http.put<DefaultEgressStatus>(path, { enabled })
      await client.invalidateQueries({ queryKey: profileKeys.vpns, exact: true })
      return status
    },
    apply: (current, enabled) => ({ ...current, enabled }),
  })
  return { query, change }
}

/** Delete: the row leaves at once and comes back if the daemon refuses. */
/** Rewrites a daemon error in the user's language (components/profiles/errors.ts). */
export type Localize = (err: unknown) => unknown

async function localized<T>(run: () => Promise<T>, localize: Localize): Promise<T> {
  try {
    return await run()
  } catch (err) {
    throw localize(err)
  }
}

export function useDeleteProfile(
  successMessage: (name: string) => string,
  localize: Localize,
  onRefused?: (err: unknown, name: string) => boolean,
) {
  return useOptimisticMutation<string, ProfileChangeResult, VPNProfile[]>({
    queryKey: profileKeys.vpns,
    mutationFn: (name) =>
      localized(async () => {
        const res = await profilesApi.remove(name)
        // Applied live (ADR-0053) unless the daemon says otherwise.
        if (res?.restart_required !== false) markRestartPending()
        return res
      }, localize),
    apply: (list, name) => list.filter((p) => p.name !== name),
    successMessage: (name) => successMessage(name),
    ...(onRefused ? { onRefused } : {}),
  })
}

/** "Importar archivo": stores the file; the form then fills its path. Not cached. */
export function useImportProfileFile() {
  return useMutation<ImportResult, unknown, ImportRequest>({ mutationFn: profilesApi.importFile })
}

/**
 * The automatic check of the "＋ Agregar" file step (ADR-0118): runs on every
 * file, certificate or folder change. Not cached; the caller passes a signal
 * and aborts the previous check when a newer one starts (and on unmount).
 */
export function useCheckProfileFile() {
  return useMutation<ImportCheckResult, unknown, { body: ImportRequest; signal: AbortSignal }>({
    mutationFn: ({ body, signal }) => profilesApi.checkFile(body, signal),
  })
}

export function useImportQR() {
  return useMutation<ImportResult, unknown, Parameters<typeof profilesApi.importQR>[0]>({ mutationFn: profilesApi.importQR })
}

export function useCheckQR() {
  return useMutation<ImportCheckResult, unknown, { body: Parameters<typeof profilesApi.checkQR>[0]; signal: AbortSignal }>({
    mutationFn: ({ body, signal }) => profilesApi.checkQR(body, signal),
  })
}

export function useUploadContainer() {
  return useMutation<ContainerUploadResult, unknown, { upload: ContainerUpload; signal: AbortSignal }>({
    mutationFn: ({ upload, signal }) => profilesApi.uploadContainer(upload, signal),
  })
}

export function useCheckContainer() {
  return useMutation<ContainerBatchResult, unknown, { body: ContainerSelection; signal: AbortSignal }>({
    mutationFn: ({ body, signal }) => profilesApi.checkContainer(body, signal),
  })
}

export function useSaveContainer() {
  return useMutation<ContainerBatchResult, unknown, ContainerSelection>({ mutationFn: profilesApi.saveContainer })
}

/** "Elegir archivo" opens the OS's own dialog when the daemon can (ADR-0105); else the browser's input. */
export function usePickAvailable() {
  return useQuery({ queryKey: profileKeys.pick, queryFn: profilesApi.pickAvailable, staleTime: 5 * 60_000, retry: false })
}

/** Opens the OS's own "Open file" dialog (one at a time). Not cached. Pass a signal: aborting it (the Add sheet closed) cancels the request, and the daemon closes the dialog. */
export function usePickProfileFile() {
  return useMutation<PickResult, unknown, AbortSignal | undefined>({ mutationFn: (signal) => profilesApi.pickFile(signal) })
}

/** "Elegir la carpeta donde están": the OS's own folder dialog (ADR-0112). */
export function usePickImportFolder() {
  return useMutation<PickFolderResult, unknown, AbortSignal | undefined>({ mutationFn: (signal) => profilesApi.pickFolder(signal) })
}

// ── Restart ───────────────────────────────────────────────────────────────

export type RestartPhase = 'idle' | 'requesting' | 'stopping' | 'starting' | 'done' | 'failed' | 'timeout' | 'reauth'

const restartPhase = createStore<RestartPhase>('idle')

export function useRestartPhase(): RestartPhase {
  return useStore(restartPhase)
}

const sleep = (ms: number) => new Promise<void>((resolve) => setTimeout(resolve, ms))

async function probeRestart(): Promise<'ready' | 'offline' | 'reauth'> {
  try {
    await profilesApi.setup()
    return 'ready'
  } catch (err) {
    return err instanceof ApiError && err.kind === 'unauthorized' ? 'reauth' : 'offline'
  }
}

export interface RestartTiming {
  stepMs: number
  /** Polls while the old daemon disconnects its tunnels (legacy: 240 × 500 ms = 2 min). */
  stopSteps: number
  /** Polls until the new daemon answers (legacy: 120 × 500 ms = 1 min). */
  startSteps: number
}

export const RESTART_TIMING: RestartTiming = { stepMs: 500, stopSteps: 240, startSteps: 120 }

/**
 * POST /api/v1/restart, then wait for the old daemon to stop answering and
 * the new one to answer (legacy studio.js:846-895), then re-read everything:
 * the new daemon may have new profiles, groups and tunnels. Rejects with the
 * daemon's error on refusal (e.g. 501 when this daemon cannot restart).
 */
export async function runRestart(
  client: ReturnType<typeof useQueryClient>,
  timing: RestartTiming = RESTART_TIMING,
): Promise<'done' | 'timeout' | 'reauth'> {
  restartPhase.set('requesting')
  try {
    await profilesApi.restart()
  } catch (err) {
    restartPhase.set('failed')
    throw err
  }
  restartPhase.set('stopping')
  let answer: Awaited<ReturnType<typeof probeRestart>> = 'ready'
  for (let i = 0; i < timing.stopSteps && answer === 'ready'; i++) {
    await sleep(timing.stepMs)
    answer = await probeRestart()
  }
  const stopped = answer === 'offline'
  if (stopped) {
    restartPhase.set('starting')
    for (let i = 0; i < timing.startSteps && answer === 'offline'; i++) {
      await sleep(timing.stepMs)
      answer = await probeRestart()
    }
  }
  if (answer === 'reauth') {
    restartPhase.set('reauth')
    return 'reauth'
  }
  if (!stopped || answer === 'offline') {
    restartPhase.set('timeout')
    return 'timeout'
  }
  pending.set(false)
  restartPhase.set('done')
  await client.invalidateQueries()
  return 'done'
}

export function resetRestartPhase(): void {
  restartPhase.set('idle')
}

// ── Group changes ─────────────────────────────────────────────────────────

export interface SaveGroupVars {
  original?: string | undefined
  name: string
  profiles: string[]
}

/** Create / update: the list shows the new group at once, rolled back on refusal. */
export function useSaveGroup(successMessage: (vars: SaveGroupVars) => string, localize: Localize) {
  return useOptimisticMutation<SaveGroupVars, unknown, Group[]>({
    queryKey: keys.groups,
    mutationFn: ({ original, name, profiles }) =>
      localized(
        () => (original ? profilesApi.updateGroup(original, profiles) : profilesApi.createGroup(name, profiles)),
        localize,
      ),
    apply: (list, { original, name, profiles }) => {
      const key = original ?? name
      const next = list.filter((g) => g.name !== key)
      return [...next, { name: key, profiles }].sort((a, b) => a.name.localeCompare(b.name))
    },
    successMessage: (vars) => successMessage(vars),
  })
}

export function useDeleteGroup(successMessage: (name: string) => string, localize: Localize) {
  return useOptimisticMutation<string, unknown, Group[]>({
    queryKey: keys.groups,
    mutationFn: (name) => localized(() => profilesApi.removeGroup(name), localize),
    apply: (list, name) => list.filter((g) => g.name !== name),
    successMessage: (name) => successMessage(name),
  })
}

export type GroupAction = 'connect' | 'disconnect' | 'reload'

export type GroupActionResult =
  | { action: 'connect'; result: GroupConnectResult }
  | { action: 'disconnect'; result: unknown }
  | { action: 'reload'; result: GroupReloadResult }

/** Connect / disconnect / reload a whole group; the live feed shows each tunnel's state. */
export function useGroupAction() {
  const client = useQueryClient()
  return useMutation<GroupActionResult, unknown, { name: string; action: GroupAction }>({
    mutationFn: async ({ name, action }): Promise<GroupActionResult> => {
      switch (action) {
        case 'connect':
          return { action, result: await profilesApi.connectGroup(name) }
        case 'disconnect':
          return { action, result: await profilesApi.disconnectGroup(name) }
        default:
          return { action: 'reload', result: await profilesApi.reloadGroup(name) }
      }
    },
    onSettled: () => client.invalidateQueries({ queryKey: keys.tunnels }),
  })
}
