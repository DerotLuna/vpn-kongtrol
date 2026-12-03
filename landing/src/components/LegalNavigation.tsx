import { useEffect } from 'react'
import { useActiveSection } from '../hooks/useActiveSection'
import SectionJumpMenu from './ui/SectionJumpMenu'

interface Section { id: string; num: string; label: string }

export default function LegalNavigation({ sections, label }: { sections: Section[]; label: string }) {
  const [active, setActive] = useActiveSection(sections.map(s => s.id), '-20% 0px -70% 0px', sections[0].id)
  useEffect(() => {
    document.querySelectorAll('.legal-layout .guide-nav-list a').forEach(link => {
      const current = link.getAttribute('href') === `#${active}`
      link.classList.toggle('active', current)
      if (current) link.setAttribute('aria-current', 'location')
      else link.removeAttribute('aria-current')
    })
  }, [active])
  return <SectionJumpMenu label={label} value={active} options={sections} onChange={id => {
    setActive(id)
    const reduced = window.matchMedia('(prefers-reduced-motion: reduce)').matches
    document.getElementById(id)?.scrollIntoView({ behavior: reduced ? 'auto' : 'smooth' })
  }} />
}
