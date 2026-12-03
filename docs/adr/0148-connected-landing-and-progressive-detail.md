# ADR-0148: Connected landing and progressive detail

Status: Superseded by ADR-0149 · Date: 2026-12-03 · Decision-makers: project maintainer (owner)

## Context

The owner asked to reduce repeated explanations, combine the route map with
the guardian underneath, make compatibility easier to read, and hide the
bottom navigation as the footer appears. Technical detail belongs in the guide
with a way back to its home-page entry point.

## Decision

Keep the slim terminal bar and document sidebars of ADR-0145, but repeat the
global links and motion control in the footer. Observe the footer to fade the
bar out; never hide it while it contains focus. Without JavaScript or the
observer, retain the bar. Respect reduced motion.

Keep ADR-0146's two-input provider diagram and native disclosure, restyle its
semantic compatibility matrix, and remove its separate output link. Follow it
with one rule-map section and one heading, with the original guardian on a
light background at the bottom. Keep `#map` and `#guardian` addresses.

Replace the nine-row home technical section with an invitation to the same
details in the localized guide. The guide links back to `#hood`. The content
and provider support do not change.

This supersedes ADR-0145 and ADR-0146 for the changed footer, transition and
provider presentation; their other decisions remain as described above.

## Verification

Build and browser checks cover both languages, all provider rows, keyboard
disclosure and table scrolling, navigation focus, motion preference,
no-JavaScript content, and the guide round trip. Inspect responsive captures.

Research: [Landing progressive detail](../research/2026-12-03-landing-progressive-detail.md).
