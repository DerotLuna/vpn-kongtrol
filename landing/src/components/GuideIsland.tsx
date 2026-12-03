import type { ReactNode } from 'react'
import type { Lang } from '../i18n'
import { useOS } from '../hooks/useOS'
import Guide from './sections/Guide'

export default function GuideIsland({ lang, children }: { lang: Lang; children?: ReactNode }) {
  const [os, setOS] = useOS()
  return <Guide os={os} setOS={setOS} lang={lang} commandReference={children} />
}
