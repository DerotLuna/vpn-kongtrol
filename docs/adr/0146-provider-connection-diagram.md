# ADR-0146: An integrated provider connection diagram

Status: Superseded by ADR-0148 · Date: 2026-12-03 · Decision-makers: project maintainer (owner)

## Context

The owner rejected the provider section's text columns, decorative joining
brace and empty transition. They selected an integrated connection diagram
over an editorial layout without a diagram.

## Decision

Replace the previous presentation with a single petroleum/jade diagram.
Two labeled inputs (official app and file/client) feed one Kongtrol hub.
Use the existing primary color mark, actual provider names and plain-language
capabilities. Explain reconnection conditionally: some apps require user action.
Do not imply a running session, live visitor data or additional VPN support.

Stack inputs above the hub on phones, retaining all names. Keep the existing
compatibility matrix and limitations in a native details/summary disclosure.
Keep text and reading order semantic; connectors are decoration, not the
sole source of meaning.

Use a compact output row as the link into the existing light guardian/rules
section. Remove the old brace, floating downward arrow and transition spacer.
The diagram stays static, providing a visual rest between existing animated
illustrations without another library or hydration cost.

This supersedes ADR-0144 only for provider presentation. Product behavior,
provider support and the guardian artwork/motion do not change.

## Verification

The landing checks cover ES/EN, native keyboard disclosure, all 15 providers,
no-JavaScript content, responsive input/hub placement from 320 to 1920px,
unclipped names and a working continuation into the rules section.
Inspect desktop/mobile captures and the section boundary before publication.

Research: [Provider diagram layout](../research/2026-12-03-provider-diagram.md).
