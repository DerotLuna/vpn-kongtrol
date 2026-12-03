import type { Lang } from '../i18n'
import { useOS } from '../hooks/useOS'
import Hero from './sections/Hero'

export default function HeroIsland({ lang }: { lang: Lang }) {
  const [os] = useOS()
  return <Hero os={os} lang={lang} />
}
