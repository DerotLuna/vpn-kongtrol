import type { Lang } from '../i18n'
import { useActiveSection } from '../hooks/useActiveSection'
import { homeWindows } from '../content/windows'
import SectionJumpMenu from './ui/SectionJumpMenu'

export default function HomeJump({ lang }: { lang: Lang }) {
  const windows = homeWindows(lang)
  const [active, setActive] = useActiveSection(windows.map(w => w.id), '-40% 0px -55% 0px')
  return <SectionJumpMenu className="home-jump" label={lang === 'es' ? 'Ir a' : 'Jump to'}
    value={active} options={windows.map(w => ({ id: w.id, num: String(w.n), label: w.name }))}
    onChange={id => {
      setActive(id)
      const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
      document.getElementById(id)?.scrollIntoView({ behavior: reduced ? 'auto' : 'smooth' })
    }} />
}
