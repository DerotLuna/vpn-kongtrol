# ADR-0142: Larger landing marks and compact favicon

Status: Partially superseded by ADR-0147 (header lockup and favicon); footer and attach-demo mark retained · Date: 2026-12-02 · Decision-makers: project maintainer (owner)

## Context and decision

The owner requested a more visible favicon, header and footer logo, and the
color mark rather than a white silhouette in the illustrated tray.

The landing favicon is a 64px PNG generated from the same primary mark, framed
with less transparent margin and no clipped artwork. The 404 page and legacy
favicon redirect use it too. The browser still determines its on-screen size.
The header uses 64px on desktop and 56px on narrow screens; the footer mark
scales to the available viewport. The attach demo uses the unfiltered color
tray mark. The panel favicon and native icons remain unchanged.

## Confirmation and impact

The generator test checks that the compact frame retains colors and edges.
Browser checks exercise the landing, mobile layout, static HTML and footer.
No new source detail, change to tunnel behavior or new external request is implied.

Research: [Landing mark visibility](../research/2026-12-02-landing-mark-visibility.md).
