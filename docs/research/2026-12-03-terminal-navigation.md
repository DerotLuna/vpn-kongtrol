# Terminal navigation and existing sidebars

Sources accessed 2026-12-03; cited by ADR-0145.

- Repository baseline `8dee35d`, `landing/src/components/ui/TmuxBar.tsx` and
  `landing/src/index.css`: the original bar is a 32px terminal strip with a
  session label, numbered mono links, solid active window and clock.
- Modern Web Guidance `navbar`, retrieved with `npx modern-web-guidance`:
  page links belong in a semantic navigation landmark; use `aria-current="page"`
  and a non-color-only active indicator. The owner's existing aesthetic can
  provide that indicator without introducing a different layout.
- Modern Web Guidance `scrollspy`: long-document contents navigation should
  retain fragment links and accessible current-section state. The repository's
  existing IntersectionObserver hook works across browsers, so no experimental
  CSS scroll-target implementation or new dependency is needed.
- [WCAG 2.2 Target Size (Minimum)](https://www.w3.org/WAI/WCAG22/Understanding/target-size-minimum.html):
  dense terminal links retain at least 24px height and pause has a 28px target.

The owner explicitly distinguished global destinations from local section
navigation: preserve the bar's appearance, remove the homepage section menu,
and lightly refine the existing document sidebars rather than replacing them.
