import type { Lang } from '../../i18n'
import type { PageId } from '../../site'

export const navigationPages: PageId[] = ['home', 'guia', 'privacidad', 'seguridad', 'terminos']

export function navigationLabels(lang: Lang): Record<PageId, string> {
  return lang === 'es'
    ? { home: 'Inicio', guia: 'Guía', privacidad: 'Privacidad', seguridad: 'Seguridad', terminos: 'Términos' }
    : { home: 'Home', guia: 'Guide', privacidad: 'Privacy', seguridad: 'Security', terminos: 'Terms' }
}
