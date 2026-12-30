// Kongtrol UI tests — choosing profiles inside a package (ZIP, ADR-0150):
// search, pagination, the 100-selection ceiling, per-row review (ADR-0118:
// a taken name is ok + exists), rename re-checks, the replace flow, the
// expired session, the batch summary with retries (reauth, restart, failed
// creations), dirty/cancel and no secret content in failures.
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { App } from '../../App'
import { RESTART_TIMING, resetRestartPhase, type VPNProfile } from '../../data/profiles'
import { FakeSocket, helperReady, json, stubFetch, type Routes } from '../../test/fakes'

function profile(name: string, type: VPNProfile['type'] = 'wireguard'): VPNProfile {
  return {
    name,
    type,
    priority: 10,
    failover: [],
    has_username_credential: false,
    has_password_credential: false,
    kill_switch_override: 'inherit',
    auto_connect: true,
  }
}

const setupDone = { setup_mode: false, needs_setup: false, restart_pending: false, config_path: '' }

function daemon(start: VPNProfile[], extra: Routes = {}) {
  const state = { profiles: [...start], down: false }
  const routes: Routes = {
    'GET /api/v1/preferences': () => json({ language: 'en', theme: '' }),
    'GET /api/v1/version': () => json({ version: 'v0.7.0' }),
    'GET /api/v1/helper/status': () => json(helperReady),
    'GET /api/v1/tunnels': () => json([]),
    'GET /api/v1/groups': () => json([]),
    'GET /api/v1/policies': () => json([]),
    'GET /api/v1/vpns': () => json(state.profiles),
    'GET /api/v1/vpns/detect': () => json([]),
    'GET /api/v1/setup': () => {
      if (state.down) {
        state.down = false
        return Promise.reject(new TypeError('down'))
      }
      return json(setupDone)
    },
    'POST /api/v1/restart': () => {
      state.down = true
      return json({ status: 'restarting' }, 202)
    },
    'POST /api/v1/vpns': (init) => {
      const body = JSON.parse(String(init?.body)) as { name: string; type: VPNProfile['type'] }
      state.profiles.push(profile(body.name, body.type))
      return json({ status: 'created', profile: body.name, restart_required: false }, 201)
    },
    ...extra,
  }
  return { state, routes }
}

const candidates = [
  { id: 'a', path: 'nord/de.conf', name: 'de', type: 'wireguard', size: 10 },
  { id: 'b', path: 'nord/se.conf', name: 'se', type: 'wireguard', size: 10 },
  { id: 'c', path: 'nord/office.ovpn', name: 'office', type: 'openvpn', size: 10 },
]
const byId = Object.fromEntries(candidates.map((candidate) => [candidate.id, candidate]))

type Body = { session_id: string; select: string[]; names: Record<string, string>; overwrite?: boolean }

/** One result per selected profile (ADR-0150); `stored` adds the saved file. */
function resultsFor(body: Body, stored: boolean, overrides: Record<string, unknown> = {}) {
  return body.select.map((id) => {
    const candidate = byId[id]!
    const name = body.names[id] ?? candidate.name
    return {
      id,
      path: candidate.path,
      name,
      type: candidate.type,
      exists: false,
      overwritten: stored && body.overwrite === true,
      included: [],
      missing: [],
      needs_credentials: false,
      ok: true,
      ...(stored ? { stored_path: `/k/${name}${candidate.type === 'openvpn' ? '.ovpn' : '.conf'}` } : {}),
      ...(overrides[id] ?? {}),
    }
  })
}

const checkRoute = (overrides: Record<string, unknown> = {}) => (init?: RequestInit) =>
  json({ status: 'checked', note: false, results: resultsFor(JSON.parse(String(init?.body)) as Body, false, overrides) })

const saveRoute = (overrides: Record<string, unknown> = {}, status = 200) => (init?: RequestInit) =>
  json({ status: 'imported', note: false, results: resultsFor(JSON.parse(String(init?.body)) as Body, true, overrides) }, status)

const esc = (dialog: HTMLElement) => fireEvent(dialog, new Event('cancel', { cancelable: true }))

/** Opens the sheet's file step and drops a ZIP, which opens the container step. */
async function openContainer(extra: Routes, list = candidates, session = 's1') {
  window.history.replaceState(null, '', '/?add=file')
  const fetchMock = stubFetch(daemon([profile('work')], {
    'POST /api/v1/vpns/import/container': () => json({ session_id: session, note: false, candidates: list }),
    ...extra,
  }).routes)
  render(<App />)
  const sheet = await screen.findByRole('dialog', { name: 'Import a VPN file' })
  await within(sheet).findByRole('button', { name: 'Choose file' })
  const zone = sheet.querySelector<HTMLElement>('.k-add-drop')!
  fireEvent.drop(zone, { dataTransfer: { files: [new File(['PK'], 'pack.zip')], types: ['Files'] } })
  await within(sheet).findByText(new RegExp(`The package contains ${list.length} profiles`))
  return { sheet, fetchMock }
}

const bodyOf = (fetchMock: ReturnType<typeof stubFetch>, key: string): Body => {
  const call = fetchMock.mock.calls.findLast(([url, init]) => `${init?.method ?? 'GET'} ${String(url)}` === key)
  return JSON.parse(String(call?.[1]?.body)) as Body
}

const called = (fetchMock: ReturnType<typeof stubFetch>, key: string) =>
  fetchMock.mock.calls.some(([url, init]) => `${init?.method ?? 'GET'} ${String(url)}` === key)

const timing = { ...RESTART_TIMING }

beforeEach(() => {
  Object.defineProperty(navigator, 'languages', { value: ['en-US'], configurable: true })
  FakeSocket.reset()
  vi.stubGlobal('WebSocket', FakeSocket)
  Object.assign(RESTART_TIMING, { stepMs: 1, stopSteps: 5, startSteps: 5 })
})

afterEach(() => {
  Object.assign(RESTART_TIMING, timing)
  resetRestartPhase()
})

const ready = async (sheet: HTMLElement) => (await within(sheet).findAllByText('Ready: WireGuard. You can save it now.'))[0]

describe('the candidate list', () => {
  it('searches and pages (25 per page, previous/next, indicator)', async () => {
    const list = Array.from({ length: 105 }, (_, i) => ({ id: `c${i}`, path: `nord/country-${i}.conf`, name: `country-${i}`, type: 'wireguard', size: 10 }))
    const { sheet } = await openContainer({ 'POST /api/v1/vpns/import/container/check': checkRoute() }, list)
    expect(within(sheet).getByText('Page 1 of 5')).toBeInTheDocument()
    expect(within(sheet).getAllByRole('checkbox')).toHaveLength(25)
    expect(within(sheet).getByRole('button', { name: 'Previous' })).toBeDisabled()

    const search = within(sheet).getByRole<HTMLInputElement>('textbox', { name: 'Search by path or name' })
    await userEvent.type(search, 'country-104')
    expect(within(sheet).getAllByRole('checkbox')).toHaveLength(1)
    expect(within(sheet).queryByText(/Page \d/)).toBeNull()
    await userEvent.clear(search)
    await within(sheet).findByText('Page 1 of 5')

    await userEvent.click(within(sheet).getByRole('button', { name: 'Next' }))
    expect(within(sheet).getByText('Page 2 of 5')).toBeInTheDocument()
    expect(within(sheet).getAllByRole('checkbox')).toHaveLength(25)
    await userEvent.click(within(sheet).getByRole('button', { name: 'Previous' }))
    expect(within(sheet).getByText('Page 1 of 5')).toBeInTheDocument()
  })

  it('stops at 100 selected; the 101st is refused with the limit line', { timeout: 30000 }, async () => {
    const list = Array.from({ length: 105 }, (_, i) => ({ id: `c${i}`, path: `nord/country-${i}.conf`, name: `country-${i}`, type: 'wireguard', size: 10 }))
    const { sheet } = await openContainer({ 'POST /api/v1/vpns/import/container/check': checkRoute() }, list)
    // Select the first 100, then the 101st is refused.
    for (let pageIndex = 0; pageIndex < 5; pageIndex++) {
      const boxes = within(sheet).getAllByRole('checkbox')
      if (pageIndex === 4) {
        fireEvent.click(boxes[0]!)
        break
      }
      for (const box of boxes) fireEvent.click(box)
      await waitFor(() => expect(within(sheet).getAllByRole<HTMLInputElement>('checkbox').every((box) => box.checked)).toBe(true))
      await userEvent.click(within(sheet).getByRole('button', { name: 'Next' }))
    }
    expect(await within(sheet).findByText('You can import up to 100 profiles at a time.')).toBeInTheDocument()
    // The refused checkbox stayed off, and the count is still 100.
    expect(within(sheet).getAllByRole<HTMLInputElement>('checkbox').every((box) => !box.checked)).toBe(true)
    expect(within(sheet).getByText('100 selected (100 maximum)')).toBeInTheDocument()
  })

  it('a superseded check (a newer selection) never surfaces as an error', async () => {
    const signals: (AbortSignal | null | undefined)[] = []
    const { sheet } = await openContainer({
      'POST /api/v1/vpns/import/container/check': (init) => {
        signals.push(init?.signal)
        if (signals.length === 1) {
          return new Promise<Response>((_, reject) => {
            init?.signal?.addEventListener('abort', () => reject(new DOMException('aborted', 'AbortError')))
          })
        }
        return checkRoute()(init)
      },
    })
    fireEvent.click(within(sheet).getAllByRole('checkbox')[0]!)
    await waitFor(() => expect(signals).toHaveLength(1))
    fireEvent.click(within(sheet).getAllByRole('checkbox')[1]!)
    await ready(sheet)
    await waitFor(() => expect(signals[0]?.aborted).toBe(true))
    expect(within(sheet).queryByRole('alert')).toBeNull()
    expect(within(sheet).getAllByText('Ready: WireGuard. You can save it now.')).toHaveLength(2)
  })
})

describe('the review of each candidate (ADR-0118)', () => {
  it('shows ok, a taken name and a refusal per row, with the what-to-do line, and blocks the save', async () => {
    const { sheet } = await openContainer({
      'POST /api/v1/vpns/import/container/check': checkRoute({
        b: { exists: true, file: 'se.conf' },
        c: { ok: false, error: 'the configuration was refused', hint: 'Remove the unsupported line and choose the package again.' },
      }),
    })
    for (const box of within(sheet).getAllByRole('checkbox')) fireEvent.click(box)
    expect(await within(sheet).findByText('Ready: WireGuard. You can save it now.')).toBeInTheDocument()
    expect(within(sheet).getByText('A profile is already saved as se.conf: change the name or replace it.')).toBeInTheDocument()
    expect(within(sheet).getByText('the configuration was refused')).toBeInTheDocument()
    expect(within(sheet).getByText('Remove the unsupported line and choose the package again.')).toBeInTheDocument()
    expect(within(sheet).getByRole('button', { name: 'Import profiles' })).toBeDisabled()
    // A content refusal is not solved by replacing: no Replace offer here.
    expect(within(sheet).queryByRole('button', { name: 'Replace' })).toBeNull()
    expect(within(sheet).getByText('Solve what is shown above to save.')).toBeInTheDocument()
  })

  it('when the only problem is a taken name, the step offers Replace with the what-to-do line', async () => {
    const { sheet } = await openContainer({
      'POST /api/v1/vpns/import/container/check': checkRoute({ b: { exists: true, file: 'se.conf' } }),
    })
    for (const box of within(sheet).getAllByRole('checkbox')) fireEvent.click(box)
    expect(await within(sheet).findByText('A profile is already saved as se.conf: change the name or replace it.')).toBeInTheDocument()
    expect(within(sheet).getByRole('button', { name: 'Import profiles' })).toBeDisabled()
    expect(within(sheet).getByText('Change the repeated names or press “Replace the existing ones”.')).toBeInTheDocument()
    expect(within(sheet).getByRole('button', { name: 'Replace' })).toBeInTheDocument()
  })

  it('a failed row never shows the candidate’s private content, only the daemon’s error and hint', async () => {
    const { sheet } = await openContainer({
      'POST /api/v1/vpns/import/container/check': (init) => {
        const body = JSON.parse(String(init?.body)) as Body
        return json({
          status: 'checked',
          note: false,
          results: resultsFor(body, false, { a: { ok: false, error: 'the configuration was refused', hint: 'Choose the package again.', content_preview: 'PrivateKey = AAAABBBB' } }),
        })
      },
    })
    fireEvent.click(within(sheet).getAllByRole('checkbox')[0]!)
    expect(await within(sheet).findByText('the configuration was refused')).toBeInTheDocument()
    expect(within(sheet).getByText('Choose the package again.')).toBeInTheDocument()
    expect(sheet.textContent).not.toContain('PrivateKey = AAAA')
  })

  it('renaming checks again with the new name; the older answer is dropped', async () => {
    const answers: (string | undefined)[] = []
    let stale: (response: Response | PromiseLike<Response>) => void = () => {}
    const { sheet, fetchMock } = await openContainer({
      'POST /api/v1/vpns/import/container/check': (init) => {
        const body = JSON.parse(String(init?.body)) as Body
        answers.push(body.names.a)
        if (answers.length === 1) {
          return new Promise<Response>((resolve) => {
            stale = resolve
          })
        }
        return checkRoute()(init)
      },
      'POST /api/v1/vpns/import/container/save': saveRoute(),
    })
    fireEvent.click(within(sheet).getAllByRole('checkbox')[0]!)
    fireEvent.click(within(sheet).getAllByRole('checkbox')[1]!)
    await ready(sheet)
    const nameBoxes = within(sheet).getAllByRole<HTMLTextAreaElement | HTMLInputElement>('textbox', { name: 'Name' })
    await userEvent.clear(nameBoxes[0]!)
    await userEvent.type(nameBoxes[0]!, 'dex')
    fireEvent.blur(nameBoxes[0]!)
    await waitFor(() => expect(answers.at(-1)).toBe('dex'))
    // The stale first answer (a taken name) lands late: it must be ignored.
    stale(json({ status: 'checked', note: false, results: [{ ...resultsFor({ session_id: 's1', select: ['a'], names: { a: 'de' } }, false)[0], exists: true, file: 'de.conf' }] }))
    await waitFor(() => expect(within(sheet).queryByText(/already saved as/)).not.toBeInTheDocument())
    await ready(sheet)
    expect(within(sheet).getAllByText('Ready: WireGuard. You can save it now.')).toHaveLength(2)

    fireEvent.click(within(sheet).getByRole('button', { name: 'Import profiles' }))
    expect(await within(sheet).findByText('Done: 2 profiles imported.')).toBeInTheDocument()
    expect(bodyOf(fetchMock, 'POST /api/v1/vpns/import/container/save').names).toMatchObject({ a: 'dex', b: 'se' })
  })

  it('a failed check (the daemon did not answer) offers "Retry the review", and the retry passes', async () => {
    let checks = 0
    const { sheet } = await openContainer({
      'POST /api/v1/vpns/import/container/check': (init) => {
        checks++
        if (checks === 1) return json({ error: 'the package could not be read', hint: 'Choose it again.', error_key: 'api.err.import_read' }, 500)
        return checkRoute()(init)
      },
    })
    fireEvent.click(within(sheet).getAllByRole('checkbox')[0]!)
    expect(await within(sheet).findByText('the package could not be read')).toBeInTheDocument()
    expect(within(sheet).getByRole('button', { name: 'Save and activate' })).toBeDisabled()
    await userEvent.click(within(sheet).getByRole('button', { name: 'Retry the review' }))
    expect(await within(sheet).findByText('Ready: WireGuard. You can save it now.')).toBeInTheDocument()
    expect(checks).toBe(2)
  })
})

describe('the save run', () => {
  it('a batch saves only (never connects), says so next to the action, and ends on the summary', async () => {
    const { sheet, fetchMock } = await openContainer({
      'POST /api/v1/vpns/import/container/check': checkRoute(),
      'POST /api/v1/vpns/import/container/save': saveRoute(),
    })
    fireEvent.click(within(sheet).getAllByRole('checkbox')[0]!)
    fireEvent.click(within(sheet).getAllByRole('checkbox')[1]!)
    await ready(sheet)
    expect(within(sheet).getByText('Saving several profiles does not connect them: connect them one by one from Home.')).toBeInTheDocument()
    await userEvent.click(within(sheet).getByRole('button', { name: 'Import profiles' }))
    expect(await within(sheet).findByText('Done: 2 profiles imported.')).toBeInTheDocument()
    expect(within(sheet).getByText('They are in Profiles; connect them whenever you like.')).toBeInTheDocument()
    expect(within(sheet).getByRole('list', { name: 'Profiles added' })).toHaveTextContent('/k/de.conf')
    expect(within(sheet).getByRole('list', { name: 'Profiles added' })).toHaveTextContent('/k/se.conf')
    const save = bodyOf(fetchMock, 'POST /api/v1/vpns/import/container/save')
    expect(save).toMatchObject({ session_id: 's1', select: ['a', 'b'], overwrite: false })
    expect(fetchMock.mock.calls.some(([url, init]) => `${init?.method ?? 'GET'} ${String(url)}` === 'POST /api/v1/vpns' && String(JSON.parse(String(init?.body)).name) === 'de')).toBe(true)
    expect(called(fetchMock, 'POST /api/v1/tunnels/de/connect')).toBe(false)
    expect(called(fetchMock, 'POST /api/v1/tunnels/se/connect')).toBe(false)
    // Everything is saved: closing asks nothing, and the session is cancelled on the way out.
    esc(sheet)
    await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Import a VPN file' })).not.toBeInTheDocument())
    // Closed (the save marked the step clean); the shell's own unsaved-changes
    // guard never opened (its closed <dialog> keeps the title in the DOM).
    expect(screen.queryByRole('alertdialog', { name: 'You have unsaved changes' })).not.toBeInTheDocument()
    expect(called(fetchMock, 'DELETE /api/v1/vpns/import/container/s1')).toBe(true)
  })

  it('one selected profile keeps the sheet’s Done step, and the taken name goes through Replace (overwrite)', async () => {
    const { sheet, fetchMock } = await openContainer({
      'POST /api/v1/vpns/import/container/check': checkRoute({ a: { exists: true, file: 'de.conf' } }),
      'POST /api/v1/vpns/import/container/save': saveRoute(),
    }, [candidates[0]!])
    expect(await within(sheet).findByText('A profile is already saved as de.conf: change the name or replace it.')).toBeInTheDocument()
    expect(within(sheet).getByRole('button', { name: 'Save and activate' })).toBeDisabled()
    await userEvent.click(within(sheet).getByRole('button', { name: 'Replace' }))
    // One profile keeps the sheet's Done step; its activation intent connects it.
    expect(await within(sheet).findByText('“de” is saved and connecting.')).toBeInTheDocument()
    expect(bodyOf(fetchMock, 'POST /api/v1/vpns/import/container/save').overwrite).toBe(true)
    await waitFor(() => expect(called(fetchMock, 'POST /api/v1/tunnels/de/connect')).toBe(true))
  })

  it('a save refused with import_exists (a race) offers Replace, and the retry works', async () => {
    let saves = 0
    const { sheet, fetchMock } = await openContainer({
      'POST /api/v1/vpns/import/container/check': checkRoute(),
      'POST /api/v1/vpns/import/container/save': (init) => {
        saves++
        const body = JSON.parse(String(init?.body)) as Body
        if (saves === 1) {
          // The daemon refuses the whole save: the taken name by its own
          // reason, the other one as blocked by it. Nothing is stored.
          return json({
            status: 'imported',
            note: false,
            results: resultsFor(body, false, {
              a: { ok: false, error: 'a file "de.conf" already exists', hint: 'Pick another name or confirm.', error_key: 'api.err.import_exists' },
              b: { ok: false, error: 'Not imported because another selected profile did not pass the review.', hint: 'Fix or remove the profiles with errors and import again.', error_key: 'api.err.import_batch_blocked' },
            }),
          }, 400)
        }
        return saveRoute()(init)
      },
    })
    fireEvent.click(within(sheet).getAllByRole('checkbox')[0]!)
    fireEvent.click(within(sheet).getAllByRole('checkbox')[1]!)
    await ready(sheet)
    await userEvent.click(within(sheet).getByRole('button', { name: 'Import profiles' }))
    expect(await within(sheet).findByText('a file "de.conf" already exists')).toBeInTheDocument()
    expect(await within(sheet).findByText('Not imported because another selected profile did not pass the review.')).toBeInTheDocument()
    expect(within(sheet).getByText('Pick another name or confirm.')).toBeInTheDocument()
    expect(within(sheet).getByRole('button', { name: 'Replace' })).toBeInTheDocument()
    expect(within(sheet).getByRole('button', { name: 'Import profiles' })).toBeDisabled()
    await userEvent.click(within(sheet).getByRole('button', { name: 'Replace' }))
    expect(await within(sheet).findByText('Done: 2 profiles imported.')).toBeInTheDocument()
    expect(saves).toBe(2)
    expect(bodyOf(fetchMock, 'POST /api/v1/vpns/import/container/save').overwrite).toBe(true)
  })

  it('an expired session (410) shows the translated refusal and a way to choose the package again', async () => {
    const { sheet, fetchMock } = await openContainer({
      'POST /api/v1/vpns/import/container/check': () =>
        json({ error: 'the package session expired', hint: 'Choose the file or folder again.', error_key: 'api.err.import_session_expired' }, 410),
    }, [candidates[0]!])
    expect(await within(sheet).findByText('the package session expired')).toBeInTheDocument()
    expect(within(sheet).getByText('Choose the file or folder again.')).toBeInTheDocument()
    expect(within(sheet).queryByRole('button', { name: 'Save and activate' })).toBeNull()
    expect(within(sheet).queryByRole('button', { name: 'Import profiles' })).toBeNull()
    await userEvent.click(within(sheet).getByRole('button', { name: 'Choose another folder or file' }))
    expect(await screen.findByRole('button', { name: 'Choose file' })).toBeInTheDocument()
    // Leaving the step cancelled the session.
    expect(called(fetchMock, 'DELETE /api/v1/vpns/import/container/s1')).toBe(true)
  })

  it('partial results: one created, one failed at creation — the summary lists both, and retry creates the missing one', async () => {
    let creates = 0
    const { sheet, fetchMock } = await openContainer({
      'POST /api/v1/vpns/import/container/check': checkRoute(),
      'POST /api/v1/vpns/import/container/save': saveRoute(),
      'POST /api/v1/vpns': (init) => {
        creates++
        const body = JSON.parse(String(init?.body)) as { name: string; type: VPNProfile['type'] }
        // The second creation fails; its retry (from the stored file) succeeds.
        if (creates === 2) return json({ error: 'the name is not valid', hint: 'Change the name and try again.', error_key: 'api.err.vpn_invalid' }, 400)
        return json({ status: 'created', profile: body.name, restart_required: false }, 201)
      },
    })
    fireEvent.click(within(sheet).getAllByRole('checkbox')[0]!)
    fireEvent.click(within(sheet).getAllByRole('checkbox')[1]!)
    await ready(sheet)
    await userEvent.click(within(sheet).getByRole('button', { name: 'Import profiles' }))
    expect(await within(sheet).findByText('1 of 2 profiles was imported.')).toBeInTheDocument()
    const added = within(sheet).getByRole('list', { name: 'Profiles added' })
    expect(added).toHaveTextContent('de')
    expect(added).not.toHaveTextContent('se')
    expect(within(sheet).getByText('File saved, but the profile could not be created for:')).toBeInTheDocument()
    expect(within(sheet).getByText('the name is not valid')).toBeInTheDocument()
    expect(within(sheet).getByText('Change the name and try again.')).toBeInTheDocument()
    // The retry creates from the stored file: no new import or save.
    await userEvent.click(within(sheet).getByRole('button', { name: 'Retry the missing ones' }))
    expect(await within(sheet).findByText('Done: 2 profiles imported.')).toBeInTheDocument()
    expect(creates).toBe(3)
    expect(called(fetchMock, 'POST /api/v1/vpns/import/container/save')).toBe(true)
    expect(fetchMock.mock.calls.filter(([url]) => String(url) === '/api/v1/vpns/import/container/save')).toHaveLength(1)
  })

  it('a failed restart only retries the restart, then continues with the remaining profiles', async () => {
    let creates = 0
    let restarts = 0
    const d = daemon([profile('work')], {
      'POST /api/v1/vpns/import/container/check': checkRoute(),
      'POST /api/v1/vpns/import/container/save': saveRoute(),
      'POST /api/v1/vpns': (init) => {
        creates++
        const body = JSON.parse(String(init?.body)) as { name: string; type: VPNProfile['type'] }
        if (creates === 1) return json({ status: 'created', profile: body.name, restart_required: true }, 201)
        d.state.profiles.push(profile(body.name, body.type))
        return json({ status: 'created', profile: body.name, restart_required: false }, 201)
      },
      'POST /api/v1/restart': () => {
        restarts++
        if (restarts === 1) return json({ error: 'the restart was refused', hint: 'Try again.', error_key: 'api.err.restart' }, 500)
        d.state.down = true
        return json({ status: 'restarting' }, 202)
      },
    })
    window.history.replaceState(null, '', '/?add=file')
    const fetchMock = stubFetch({
      ...d.routes,
      'POST /api/v1/vpns/import/container': () => json({ session_id: 's1', note: false, candidates }),
    })
    render(<App />)
    const sheet = await screen.findByRole('dialog', { name: 'Import a VPN file' })
    await within(sheet).findByRole('button', { name: 'Choose file' })
    const zone = sheet.querySelector<HTMLElement>('.k-add-drop')!
    fireEvent.drop(zone, { dataTransfer: { files: [new File(['PK'], 'pack.zip')], types: ['Files'] } })
    await within(sheet).findByText(/The package contains 3 profiles/)
    fireEvent.click(within(sheet).getAllByRole('checkbox')[0]!)
    fireEvent.click(within(sheet).getAllByRole('checkbox')[1]!)
    await ready(sheet)
    await userEvent.click(within(sheet).getByRole('button', { name: 'Import profiles' }))

    expect(await within(sheet).findByText('It is saved, but Kongtrol did not restart.')).toBeInTheDocument()
    expect(within(sheet).getByText('1 of 2 profiles was imported.')).toBeInTheDocument()
    expect(within(sheet).getByText('1 profile is still to be created, once Kongtrol finishes restarting.')).toBeInTheDocument()
    expect(restarts).toBe(1)
    expect(creates).toBe(1)

    await userEvent.click(within(sheet).getByRole('button', { name: 'Retry the restart' }))
    expect(await within(sheet).findByText('Done: 2 profiles imported.')).toBeInTheDocument()
    // The retry ran only the restart plus the remaining creation.
    expect(restarts).toBe(2)
    expect(creates).toBe(2)
    expect(fetchMock.mock.calls.filter(([url]) => String(url) === '/api/v1/vpns/import/container/save')).toHaveLength(1)
  })

  it('the daemon restarting mid-batch (reauth) hands over to the sheet’s reauth banner', async () => {
    let restarted = false
    const { sheet, fetchMock } = await openContainer({
      'POST /api/v1/vpns/import/container/check': checkRoute(),
      'POST /api/v1/vpns/import/container/save': saveRoute(),
      'POST /api/v1/vpns': () => json({ status: 'created', profile: 'de', restart_required: true }, 201),
      'POST /api/v1/restart': () => {
        restarted = true
        return json({ status: 'restarting' }, 202)
      },
      // The replacement daemon does not know this browser's session.
      'GET /api/v1/setup': () => (restarted ? json({}, 401) : json(setupDone)),
    }, [candidates[0]!])
    expect(await within(sheet).findByText('Ready: WireGuard. You can save it now.')).toBeInTheDocument()
    // One profile, "Guardar y activar".
    await userEvent.click(within(sheet).getByRole('button', { name: 'Save and activate' }))
    expect(await screen.findByText('Your profile was saved. Reopen the dashboard to continue.')).toBeInTheDocument()
    expect(called(fetchMock, 'POST /api/v1/tunnels/de/connect')).toBe(false)
  })
})

describe('dirty and cancel', () => {
  it('the step is dirty while the container is open: closing asks first, and leaving cancels the session', async () => {
    const { sheet, fetchMock } = await openContainer({ 'POST /api/v1/vpns/import/container/check': checkRoute() })
    esc(sheet)
    expect(await within(sheet).findByText('You have unsaved changes')).toBeInTheDocument()
    await userEvent.click(within(sheet).getByRole('button', { name: 'Discard' }))
    await waitFor(() => expect(screen.queryByRole('dialog', { name: 'Import a VPN file' })).not.toBeInTheDocument())
    expect(called(fetchMock, 'DELETE /api/v1/vpns/import/container/s1')).toBe(true)
  })

  it('a second upload opens a new session and never reuses the first', async () => {
    const uploads: (string | undefined)[] = []
    const { sheet, fetchMock } = await openContainer({
      'POST /api/v1/vpns/import/container/check': checkRoute(),
      'POST /api/v1/vpns/import/container': (init) => {
        const body = init?.body instanceof FormData ? String(init.body.get('package_name')) : 'zip'
        uploads.push(body)
        return json({ session_id: `s${uploads.length}`, note: false, candidates })
      },
    })
    await userEvent.click(within(sheet).getAllByRole('checkbox')[0]!)
    await ready(sheet)
    // "Choose another file" leaves the container step: the first session is cancelled.
    await userEvent.click(within(sheet).getByRole('button', { name: 'Choose another file' }))
    await within(sheet).findByRole('button', { name: 'Choose file' })
    expect(called(fetchMock, 'DELETE /api/v1/vpns/import/container/s1')).toBe(true)
    // A new ZIP opens a new session (s2), not the old one.
    const zone = sheet.querySelector<HTMLElement>('.k-add-drop')!
    fireEvent.drop(zone, { dataTransfer: { files: [new File(['PK'], 'pack2.zip')], types: ['Files'] } })
    await within(sheet).findByText(/The package contains 3 profiles/)
    expect(uploads).toEqual(['zip', 'zip'])
    await userEvent.click(within(sheet).getAllByRole('checkbox')[0]!)
    await within(sheet).findByText('Ready: WireGuard. You can save it now.')
    const check = bodyOf(fetchMock, 'POST /api/v1/vpns/import/container/check')
    expect(check.session_id).toBe('s2')
  })
})
