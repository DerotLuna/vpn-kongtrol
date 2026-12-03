import type { Lang } from '../i18n'
interface SectionWindow { n: number; name: string; id: string }

export function homeWindows(lang: Lang): SectionWindow[] {
  const names = lang === 'es'
    ? ['motd', 'empezar', 'pasos', 'vpns', 'control', 'mapa', 'seguridad', 'detalles', 'instalar']
    : ['motd', 'start', 'steps', 'vpns', 'control', 'map', 'security', 'details', 'install']
  return ['motd', 'start', 'steps', 'vpns', 'guardian', 'map', 'check', 'hood', 'install']
    .map((id, n) => ({ id, n, name: names[n] }))
}
