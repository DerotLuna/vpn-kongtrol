// Kongtrol UI — choosing the profiles inside a package (ZIP, .tblk, .visc) · v1.1.0 · 2026-12-27
//
// The daemon opened the container into an in-memory session (ADR-0150:
// { session_id, candidates, note }). Here the user searches, selects (up to
// 100), renames and reviews each one (the check stores nothing, ADR-0118);
// "Importar perfiles" then stores the chosen files and creates one Kongtrol
// profile per stored file. The commit is not atomic (ADR-0150): the answer
// carries one result per profile, so the summary lists what was created and
// what failed — with retries that never re-import a stored file (the session
// is discarded by a save that stored something; the retry creates from
// stored_path, and after a failed restart it retries only the restart).
//
// A name the daemon already has comes back from a check as ok + exists
// (ADR-0118 style): the row says so and the user renames it or presses
// "Reemplazar los existentes" — that save sends overwrite. If a save is
// nevertheless refused with import_exists results (a race), the same choice
// appears; the session is still alive, so it works.
//
// The step is dirty while a container is open and clean once a save stored
// something; leaving it (back, another container, sheet closed, unmount)
// always cancels the session. Check answers for an older selection or name
// are dropped, and an aborted (superseded) check is a cancel, not an error.
import { useEffect, useMemo, useRef, useState } from 'react'
import { ApiError, isAbort } from '../../api/client'
import { describeError } from '../../api/errors'
import { usePreferences } from '../../app/preferences-context'
import {
  profilesApi,
  useCheckContainer,
  useSaveContainer,
  type ContainerBatchItem,
  type ContainerUploadResult,
  type VPNProfile,
} from '../../data/profiles'
import { Button } from '../ui/Button'
import { TextField } from '../ui/Field'
import { Banner } from '../ui/States'
import { ArrowLeftIcon } from '../profiles/icons'
import { emptyDraft, toRequest } from '../profiles/draft'
import { useSaveAndActivate, type SaveIntent } from './activate'
import { ActivateFooter, ErrorBanner } from './parts'

const PAGE_SIZE = 25
const MAX_SELECTED = 100
const EXPIRED = 'api.err.import_session_expired'
const EXISTS = 'api.err.import_exists'
/** A profile that passed the review but was not stored because another selected one failed. */
const BLOCKED = 'api.err.import_batch_blocked'

interface Props {
  upload: ContainerUploadResult
  profiles: readonly VPNProfile[]
  onBack: () => void
  onChange: () => void
  onDone: (name: string, path: string, reauth: boolean, provider: string | undefined, connect: boolean) => void
  onDirty: (dirty: boolean) => void
}

const selectionKey = (ids: readonly string[], names: Readonly<Record<string, string>>) =>
  JSON.stringify(ids.slice().sort().map((id) => [id, names[id] ?? '']))

/** One profile the run got through: file stored and Kongtrol profile created. */
interface Created {
  name: string
  path: string
  provider?: string
  type: 'wireguard' | 'openvpn'
}

/** A file that was stored but whose Kongtrol profile could not be created (retryable from stored_path). */
interface CreateFailure {
  item: ContainerBatchItem
  error: unknown
}

type RunOutcome =
  | { kind: 'done' }
  | { kind: 'reauth'; item: ContainerBatchItem }
  | { kind: 'restartFailed'; item: ContainerBatchItem; rest: ContainerBatchItem[] }

interface RunResult {
  outcome: RunOutcome
  created: Created[]
  failures: CreateFailure[]
}

export function ContainerStep({ upload, profiles, onBack, onChange, onDone, onDirty }: Props) {
  const { t } = usePreferences()
  const initial = upload.candidates.length === 1 ? [upload.candidates[0]!.id] : []
  const [selected, setSelected] = useState<string[]>(initial)
  const [names, setNames] = useState<Record<string, string>>(() => Object.fromEntries(upload.candidates.map((candidate) => [candidate.id, candidate.name])))
  const [credentials, setCredentials] = useState<Record<string, { username: string; password: string }>>({})
  const [query, setQuery] = useState('')
  const [page, setPage] = useState(0)
  const [results, setResults] = useState<ContainerBatchItem[]>([])
  const [checkedKey, setCheckedKey] = useState<string | null>(null)
  const [error, setError] = useState<unknown>(null)
  const [expired, setExpired] = useState(false)
  const [saving, setSaving] = useState(false)
  const [created, setCreated] = useState<Created[]>([])
  const [createFailed, setCreateFailed] = useState<CreateFailure[]>([])
  const [pending, setPending] = useState<ContainerBatchItem[]>([])
  const [summary, setSummary] = useState(false)
  /** The check in flight: a newer one aborts it, and so does leaving the step. */
  const checking = useRef<AbortController | null>(null)
  const checkSeq = useRef(0)
  /** After a failed restart: what still awaits creation once it succeeds. */
  const pendingRef = useRef<ContainerBatchItem[]>([])
  /** The profile whose restart failed (it is saved; a reauth after the retry reports it). */
  const restartItem = useRef<ContainerBatchItem | null>(null)
  const checkContainer = useCheckContainer()
  const saveContainer = useSaveContainer()
  const act = useSaveAndActivate()
  const intent = useRef<SaveIntent>('activate')

  const filtered = useMemo(() => {
    const needle = query.trim().toLocaleLowerCase()
    return upload.candidates.filter((candidate) => !needle || candidate.path.toLocaleLowerCase().includes(needle) || candidate.name.toLocaleLowerCase().includes(needle))
  }, [query, upload.candidates])
  const pages = Math.max(1, Math.ceil(filtered.length / PAGE_SIZE))
  const visible = filtered.slice(page * PAGE_SIZE, (page + 1) * PAGE_SIZE)
  const resultByID = useMemo(() => new Map(results.map((item) => [item.id, item])), [results])
  const currentKey = selectionKey(selected, names)
  const selectedResults = selected.map((id) => resultByID.get(id)).filter((item): item is ContainerBatchItem => !!item)
  // Per-row answers only while they belong to this exact selection and names.
  const current = selected.length > 0 && checkedKey === currentKey && selectedResults.length === selected.length
  const taken = current && selectedResults.some((item) => (item.ok && item.exists) || item.error_key === EXISTS)
  // Replacing is the answer when a taken name is the only thing in the way: the
  // daemon refuses the whole save for it and marks the rest as blocked by it.
  const replaceable = current && selectedResults.every((item) => item.ok || item.error_key === EXISTS || item.error_key === BLOCKED)
  const allOK = current && !taken && selectedResults.every((item) => item.ok)
  const busy = saving || act.busy
  const notStored = results.filter((item) => !(item.ok && item.stored_path))
  const blocked = expired
    ? null
    : selected.length === 0
      ? t('add.container.selectFirst')
      : checkContainer.isPending
        ? t('add.file.waitCheck')
        : allOK
          ? null
          : taken && replaceable
            ? t('add.container.replaceFirst')
            : t('add.file.fixFirst')

  const runCheck = async (ids = selected, currentNames = names) => {
    checking.current?.abort()
    const controller = new AbortController()
    checking.current = controller
    const seq = ++checkSeq.current
    const expected = selectionKey(ids, currentNames)
    setCheckedKey(null)
    setError(null)
    if (ids.length === 0) return
    try {
      const answer = await checkContainer.mutateAsync({ body: { session_id: upload.session_id, select: ids, names: currentNames }, signal: controller.signal })
      // A newer selection or name replaced this check: drop the answer.
      if (seq !== checkSeq.current) return
      setResults(answer.results)
      setCheckedKey(expected)
    } catch (err) {
      if (isAbort(err) || seq !== checkSeq.current) return
      if (err instanceof ApiError && err.key === EXPIRED) {
        setExpired(true)
        setError(err)
      } else setError(err)
    }
  }

  useEffect(() => {
    onDirty(true)
    // Deferred like the file step's incoming-files effect: the check's state
    // updates must not run synchronously inside the effect.
    let cancelled = false
    queueMicrotask(() => {
      if (!cancelled && initial.length === 1) void runCheck(initial)
    })
    return () => {
      cancelled = true
      checking.current?.abort()
      // Leaving the step (back, another container, sheet closed) ends the session.
      void profilesApi.cancelContainer(upload.session_id).catch(() => undefined)
    }
    // The upload identifies one immutable container session.
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [upload.session_id])

  const toggle = (id: string) => {
    const next = selected.includes(id) ? selected.filter((item) => item !== id) : [...selected, id]
    if (next.length > MAX_SELECTED) {
      // An ApiError, so the banner reads the message + its own "what to do" (api/errors.ts).
      setError(new ApiError('server', 0, { error: t('add.container.tooMany'), hint: t('add.container.tooMany.fix') }))
      return
    }
    setSelected(next)
    void runCheck(next)
  }

  /** Creates one Kongtrol profile per stored file; the import itself already happened. */
  const runCreations = async (items: ContainerBatchItem[]): Promise<RunResult> => {
    const createdNow: Created[] = []
    const failures: CreateFailure[] = []
    for (const item of items) {
      const credential = credentials[item.id] ?? { username: '', password: '' }
      const draft = {
        ...emptyDraft(item.type),
        name: item.name,
        config: item.stored_path ?? '',
        authMethod: item.needs_credentials ? ('credentials' as const) : ('certificate' as const),
        username: credential.username,
        password: credential.password,
      }
      const record: Created = { name: item.name, path: item.stored_path ?? '', type: item.type, ...(item.provider !== undefined ? { provider: item.provider } : {}) }
      try {
        // Several profiles at once are save-only (ADR-0115): only one may be activated.
        const outcome = await act.run(toRequest(draft, 'create'), selected.length === 1 ? intent.current : 'save')
        if (outcome === 'reauth') return { outcome: { kind: 'reauth', item }, created: createdNow, failures }
        if (outcome === 'failed') {
          // The profile is saved; only the restart failed (activate.ts).
          createdNow.push(record)
          setCreated((list) => [...list, record])
          return { outcome: { kind: 'restartFailed', item, rest: items.slice(items.indexOf(item) + 1) }, created: createdNow, failures }
        }
      } catch (err) {
        // The browser session is gone (the daemon restarted): the sheet's reauth banner takes over.
        if (err instanceof ApiError && err.kind === 'unauthorized') return { outcome: { kind: 'reauth', item }, created: createdNow, failures }
        failures.push({ item, error: err })
        continue
      }
      createdNow.push(record)
      setCreated((list) => [...list, record])
    }
    return { outcome: { kind: 'done' }, created: createdNow, failures }
  }

  /** After a creation run: hand over on reauth, stay on the step for one restart failure, otherwise land on the summary. */
  const settle = (run: RunResult, notStoredCount: number) => {
    if (run.outcome.kind === 'reauth') {
      onDirty(false)
      onDone(run.outcome.item.name, run.outcome.item.stored_path ?? '', true, run.outcome.item.provider, false)
      return
    }
    if (run.outcome.kind === 'restartFailed') {
      restartItem.current = run.outcome.item
      pendingRef.current = run.outcome.rest
      // One profile: the footer's restart banner with its retry, like the file step.
      if (selected.length > 1) {
        setPending(run.outcome.rest)
        setSummary(true)
      }
      return
    }
    if (run.failures.length > 0 || notStoredCount > 0 || selected.length > 1) {
      setSummary(true)
      return
    }
    const first = run.created[0] ?? created[0]
    if (first) {
      onDirty(false)
      onDone(first.name, first.path, false, first.provider, intent.current === 'activate')
    }
  }

  const save = async (overwrite = false) => {
    if (busy) return
    if (!(overwrite ? replaceable : allOK)) return
    setSaving(true)
    setError(null)
    let answer: ContainerBatchItem[]
    try {
      const res = await saveContainer.mutateAsync({ session_id: upload.session_id, select: selected, names, overwrite })
      answer = res.results
    } catch (err) {
      if (err instanceof ApiError && err.key === EXPIRED) {
        setExpired(true)
        setError(err)
      } else if (err instanceof ApiError && Array.isArray(err.body.results)) {
        // The whole save was refused before writing anything: the results
        // belong to this selection, so the rows show them and the session
        // stays for a rename + retry (or "Reemplazar los existentes").
        setResults(err.body.results as unknown as ContainerBatchItem[])
        setCheckedKey(currentKey)
      } else setError(err)
      setSaving(false)
      return
    }
    if (!answer.some((item) => item.ok && item.stored_path)) {
      // Nothing was stored either (one result per profile, none ok).
      setResults(answer)
      setCheckedKey(currentKey)
      setSaving(false)
      return
    }
    // A save that stored something discarded the session: nothing re-imports.
    setResults(answer)
    setCheckedKey(null)
    onDirty(false)
    const good = answer.filter((item) => item.ok && item.stored_path)
    const run = await runCreations(good)
    setCreateFailed((list) => [...list, ...run.failures])
    setSaving(false)
    settle(run, answer.length - good.length)
  }

  const retryRestart = async () => {
    const outcome = await act.retryRestart()
    if (outcome === 'failed') return
    if (outcome === 'reauth') {
      const item = restartItem.current
      if (item) {
        onDirty(false)
        onDone(item.name, item.stored_path ?? '', true, item.provider, false)
      }
      return
    }
    const rest = pendingRef.current
    pendingRef.current = []
    setPending([])
    const run = await runCreations(rest)
    setCreateFailed((list) => [...list, ...run.failures])
    settle(run, notStored.length)
  }

  /** Retries only the failed creations, from their stored files (never a re-import). */
  const retryCreate = async () => {
    const items = createFailed.map((failure) => failure.item)
    setCreateFailed([])
    const run = await runCreations(items)
    setCreateFailed((list) => [...list, ...run.failures])
    settle(run, notStored.length)
  }

  const replaceButton = taken && replaceable && (
    <Button variant="danger" loading={busy} onClick={() => void save(true)}>{t('profiles.import.replace')}</Button>
  )

  if (summary) {
    const clean = notStored.length === 0 && createFailed.length === 0 && pending.length === 0
    const total = created.length + pending.length + createFailed.length + notStored.length
    const first = created[0]
    return (
      <div className="k-add__step k-add-container">
        <Banner
          tone={clean ? 'ok' : 'caution'}
          title={clean
            ? t(created.length === 1 ? 'add.container.done.one' : 'add.container.done', { count: created.length })
            : t(created.length === 1 ? 'add.container.donePartial.one' : 'add.container.donePartial', { count: created.length, total })}
        >
          <span>{t(clean ? 'add.container.done.what' : 'add.container.donePartial.what')}</span>
        </Banner>
        {created.length > 0 && (
          <ul className="k-add-container__summary" aria-label={t('add.container.createdList')}>
            {created.map((item) => (
              <li key={item.path}>
                <span className="mono">{item.name}</span>
                <span>{item.type === 'wireguard' ? 'WireGuard' : 'OpenVPN'}</span>
                <code className="mono">{item.path}</code>
              </li>
            ))}
          </ul>
        )}
        {act.phase === 'restartFailed' && (
          <Banner
            tone="caution"
            title={t('add.restartFailed')}
            urgent
            actions={<Button variant="outlined" size="sm" loading={busy} onClick={() => void retryRestart()}>{t('add.restartRetry')}</Button>}
          >
            <span>{t('add.restartFailed.fix')}</span>
          </Banner>
        )}
        {pending.length > 0 && (
          <p className="k-add__small">{t(pending.length === 1 ? 'add.container.pending.one' : 'add.container.pending', { count: pending.length })}</p>
        )}
        {createFailed.length > 0 && (
          <div role="alert" className="k-add-container__failures">
            <p className="k-add__lead">{t('add.container.notCreated')}</p>
            {createFailed.map((failure) => {
              const text = describeError(failure.error, t)
              return (
                <div key={failure.item.id} className="k-add-container__failure">
                  <strong>{failure.item.name}</strong>
                  <p className="k-field__error"><strong>{text.message}</strong> <span>{text.fix}</span></p>
                </div>
              )
            })}
            <Button variant="outlined" size="sm" loading={busy} onClick={() => void retryCreate()}>{t('add.container.retry')}</Button>
          </div>
        )}
        {notStored.length > 0 && (
          <div role="alert" className="k-add-container__failures">
            <p className="k-add__lead">{t('add.container.notStored')}</p>
            {notStored.map((item) => (
              <div key={item.id} className="k-add-container__failure">
                <strong>{item.name}</strong>
                {item.error && (
                  <p className="k-field__error"><strong>{item.error}</strong> {item.hint && <span>{item.hint}</span>}</p>
                )}
              </div>
            ))}
            <p className="k-add__small">{t('add.container.notStored.fix')}</p>
          </div>
        )}
        <footer className="k-dialog__actions k-add__actions">
          <Button variant="text" className="k-add__back" icon={<ArrowLeftIcon />} onClick={onChange} disabled={busy}>
            {t('add.file.change')}
          </Button>
          {first && (
            <Button
              data-autofocus=""
              disabled={busy}
              onClick={() => onDone(first.name, first.path, false, first.provider, false)}
            >
              {t('add.finish')}
            </Button>
          )}
        </footer>
      </div>
    )
  }

  return (
    <form className="k-add__step k-add-container" onSubmit={(event) => { event.preventDefault(); intent.current = 'activate'; void save() }} noValidate>
      <p className="k-add__lead">{t('add.container.lead', { count: upload.candidates.length })}</p>
      {upload.note && <Banner tone="caution" title={t('add.container.omitted')}><span>{t('add.container.omitted.fix')}</span></Banner>}
      <TextField label={t('add.container.search')} value={query} onChange={(event) => { setQuery(event.target.value); setPage(0) }} autoComplete="off" />
      <p className="k-add__small" aria-live="polite">
        {checkContainer.isPending ? t('add.container.checking') : t('add.container.selected', { count: selected.length })}
      </p>
      <div className="k-add-container__list">
        {visible.map((candidate) => {
          // Only answers for the current selection and names (an older check is dropped).
          const result = current ? resultByID.get(candidate.id) : undefined
          const checked = selected.includes(candidate.id)
          return (
            <div key={candidate.id} className="k-add-container__candidate">
              <label>
                <input type="checkbox" checked={checked} onChange={() => toggle(candidate.id)} />
                <span className="mono">{candidate.path}</span>
                <span>{candidate.type === 'wireguard' ? 'WireGuard' : 'OpenVPN'}</span>
              </label>
              {checked && <TextField label={t('add.field.name')} value={names[candidate.id] ?? ''} onChange={(event) => {
                const next = { ...names, [candidate.id]: event.target.value }
                setNames(next)
                setCheckedKey(null)
              }} onBlur={() => void runCheck()} autoComplete="off" error={profiles.some((profile) => profile.name.toLocaleLowerCase() === (names[candidate.id] ?? '').trim().toLocaleLowerCase()) ? { message: t('profiles.check.nameTaken', { name: names[candidate.id] ?? '' }), fix: t('profiles.check.nameTaken.fix', { name: names[candidate.id] ?? '' }) } : null} />}
              {checked && result?.needs_credentials && <div className="k-add-container__credentials">
                <TextField label={t('profiles.field.username')} value={credentials[candidate.id]?.username ?? ''} onChange={(event) => setCredentials((currentList) => ({ ...currentList, [candidate.id]: { username: event.target.value, password: currentList[candidate.id]?.password ?? '' } }))} autoComplete="off" />
                <TextField label={t('profiles.field.password')} type="password" value={credentials[candidate.id]?.password ?? ''} onChange={(event) => setCredentials((currentList) => ({ ...currentList, [candidate.id]: { username: currentList[candidate.id]?.username ?? '', password: event.target.value } }))} autoComplete="new-password" />
              </div>}
              {checked && result && !result.ok && <p className="k-field__error" role="alert"><strong>{result.error}</strong> {result.hint && <span>{result.hint}</span>}</p>}
              {checked && result?.ok && result.exists && <p className="k-add__small">{t('add.container.taken', { file: result.file ?? result.name })}</p>}
              {checked && result?.ok && !result.exists && <p className="k-add__small">{t('add.file.checkOk', { type: candidate.type === 'wireguard' ? 'WireGuard' : 'OpenVPN' })}</p>}
            </div>
          )
        })}
      </div>
      {pages > 1 && <div className="k-add-container__pages">
        <Button variant="outlined" size="sm" disabled={page === 0} onClick={() => setPage((value) => value - 1)}>{t('add.container.previous')}</Button>
        <span>{t('add.container.page', { page: page + 1, pages })}</span>
        <Button variant="outlined" size="sm" disabled={page + 1 >= pages} onClick={() => setPage((value) => value + 1)}>{t('add.container.next')}</Button>
      </div>}
      {expired ? (
        // The session is gone (10 minutes idle, or it was cancelled): nothing
        // to retry here — the error says why, the action chooses the file again.
        <>
          {error !== null && <ErrorBanner error={error} />}
          <footer className="k-dialog__actions k-add__actions">
            <Button variant="text" className="k-add__back" icon={<ArrowLeftIcon />} onClick={onBack} disabled={busy}>
              {t('add.back')}
            </Button>
            <Button onClick={onChange} data-autofocus="">{t('add.container.rechoose')}</Button>
          </footer>
        </>
      ) : (
        <>
          {error !== null && (
            <ErrorBanner
              error={error}
              actions={checkContainer.isPending ? undefined : (
                <Button variant="outlined" size="sm" onClick={() => void runCheck()}>{t('add.container.retryCheck')}</Button>
              )}
            />
          )}
          {replaceButton}
          {selected.length > 1 ? (
            <>
              {blocked && <p className="k-add__note k-add__small k-add__blocked" aria-live="polite">{busy && act.intent === 'save' ? t('add.saving') : blocked}</p>}
              <p className="k-add__note" aria-live="polite">{t('add.container.batch')}</p>
              <footer className="k-dialog__actions k-add__actions">
                <Button variant="text" className="k-add__back" icon={<ArrowLeftIcon />} onClick={onBack} disabled={busy}>{t('add.back')}</Button>
                <Button variant="outlined" onClick={onChange} disabled={busy}>{t('add.file.change')}</Button>
                <Button type="submit" loading={busy} disabled={!!blocked || busy} onClick={() => { intent.current = 'save' }}>{t('add.container.save')}</Button>
              </footer>
            </>
          ) : (
            <ActivateFooter
              phase={act.phase}
              intent={act.intent}
              blocked={blocked}
              onBack={onBack}
              onRetry={() => void retryRestart()}
              onSaveOnly={() => { intent.current = 'save'; void save() }}
            />
          )}
          {selected.length <= 1 && <Button variant="text" size="sm" onClick={onChange} disabled={busy}>{t('add.file.change')}</Button>}
        </>
      )}
    </form>
  )
}
