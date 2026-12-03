import type { Lang } from '../i18n'
import type { TmuxWindow } from '../components/ui/TmuxBar'

export function homeWindows(lang: Lang): TmuxWindow[] {
  const names = lang === 'es'
    ? ['motd', 'empezar', 'pasos', 'vpns', 'control', 'mapa', 'seguridad', 'detalles', 'instalar']
    : ['motd', 'start', 'steps', 'vpns', 'control', 'map', 'security', 'details', 'install']
  return ['motd', 'start', 'steps', 'vpns', 'guardian', 'map', 'check', 'hood', 'install']
    .map((id, n) => ({ id, n, name: names[n] }))
}

export function guideWindows(lang: Lang): TmuxWindow[] {
  const names = lang === 'es'
    ? ['inicio', 'antes', 'instalar', 'init', 'up', 'reglas', 'doctor', 'panel', 'diario', 'debug', 'update']
    : ['start', 'before', 'install', 'init', 'up', 'rules', 'doctor', 'panel', 'daily', 'debug', 'update']
  return ['quickstart', 'prereqs', 'install', 'wizard', 'connect', 'policies', 'doctor', 'dashboard', 'daily', 'trouble', 'update']
    .map((id, n) => ({ id, n, name: names[n] }))
}
