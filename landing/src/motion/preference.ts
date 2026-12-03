export const motionEvent = 'kongtrol:motion'
const key = 'kg-motion-paused'

export function motionPaused() {
  return document.documentElement.hasAttribute('data-motion-paused')
}

export function setMotionPaused(paused: boolean) {
  document.documentElement.toggleAttribute('data-motion-paused', paused)
  try { localStorage.setItem(key, paused ? '1' : '0') } catch { /* Storage is optional. */ }
  window.dispatchEvent(new Event(motionEvent))
}

export function restoreMotionPreference() {
  let paused = false
  try { paused = localStorage.getItem(key) === '1' } catch { /* Storage is optional. */ }
  document.documentElement.setAttribute('data-motion-ready', '')
  setMotionPaused(paused)
}

export function subscribeMotion(notify: () => void) {
  const query = matchMedia('(prefers-reduced-motion: reduce)')
  query.addEventListener('change', notify)
  window.addEventListener(motionEvent, notify)
  return () => {
    query.removeEventListener('change', notify)
    window.removeEventListener(motionEvent, notify)
  }
}

export function motionDisabled() {
  return !document.documentElement.hasAttribute('data-motion-ready')
    || motionPaused() || matchMedia('(prefers-reduced-motion: reduce)').matches
}
