import { useEffect, useState, useSyncExternalStore } from 'react'
import type { Lang } from '../i18n'
import { motionPaused, restoreMotionPreference, setMotionPaused, subscribeMotion } from '../motion/preference'
import './motion-control.css'

// feature:brand_motion
export default function MotionControl({ lang }: { lang: Lang }) {
  const [ready, setReady] = useState(false)
  const paused = useSyncExternalStore(subscribeMotion, motionPaused, () => false)
  useEffect(() => { restoreMotionPreference(); setReady(true) }, [])
  if (!ready) return null
  const label = lang === 'es'
    ? (paused ? 'Reanudar animaciones' : 'Pausar animaciones')
    : (paused ? 'Resume animations' : 'Pause animations')
  return <button type="button" className="motion-control" onClick={() => setMotionPaused(!paused)}>
    <span aria-hidden="true">{paused ? '▶' : 'Ⅱ'}</span> {label}
  </button>
}
