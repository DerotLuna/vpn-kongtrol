// Kongtrol UI kit — StatusPill · v0.2.0 · 2026-11-18
//
// Connected = jade, connecting = steel, caution = amber, error = red.
// Idle, unknown and enabled settings stay neutral. Words carry the state:
// brand jade or a primary action alone never implies a connected tunnel.
import type { ReactNode } from 'react'

export type PillTone = 'ok' | 'connecting' | 'caution' | 'bad' | 'idle' | 'unknown' | 'on'

export function StatusPill({ tone, children }: { tone: PillTone; children: ReactNode }) {
  return <span className={tone === 'idle' ? 'pill' : `pill ${tone}`}>{children}</span>
}
