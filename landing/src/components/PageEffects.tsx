import type { Lang } from '../i18n'
import type { PageId } from '../site'
import { useLangRouting } from '../hooks/usePreferences'
import { useKonami } from '../hooks/useKonami'
import { useReveal } from '../hooks/useReveal'
import LangSuggest from './ui/LangSuggest'
import { useSmoothScroll } from '../hooks/useSmoothScroll'
import MotionControl from './MotionControl'

export default function PageEffects({ page, lang }: { page: PageId; lang: Lang }) {
  const { suggest, dismiss } = useLangRouting(page, lang)
  useKonami()
  useReveal()
  useSmoothScroll(page === 'home')
  return <>
    <LangSuggest page={page} suggest={suggest} onDismiss={dismiss} />
    <MotionControl lang={lang} />
  </>
}
