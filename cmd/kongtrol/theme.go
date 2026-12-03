package main

// ═══════════════════════════════════════════════════════════════════════════
// Petroleum + jade CLI theme — v3.0.0 · 2026-12-02
// Same dark roles as assets/brand/palette.css; amber is reserved for caution.
// Truecolor hex; lipgloss/termenv downsample on 256/16-color terminals and
// NO_COLOR / --plain strip styling entirely.
// ═══════════════════════════════════════════════════════════════════════════

import "github.com/charmbracelet/lipgloss"

// ── Palette tokens ────────────────────────────────────────────────────────────

var (
	colSignal   = lipgloss.Color("#42d6ac")
	colSignalHi = lipgloss.Color("#79e4c3")
	colCaution  = lipgloss.Color("#f5c477")
	colSteel    = lipgloss.Color("#9dc9da")
	colText     = lipgloss.Color("#f4f7f5")
	colMuted    = lipgloss.Color("#b6cbd1")
	colDim      = lipgloss.Color("#b2cbd3")
	colDanger   = lipgloss.Color("#ff9387")
	colRule     = lipgloss.Color("#285469")
	colBarBg    = lipgloss.Color("#103044")

	colJadeDeep = lipgloss.Color("#006b57")
	colJadeMid  = lipgloss.Color("#009f82")
)

// ── Semantic styles — the single source for every command ────────────────────

var (
	styleOK     = lipgloss.NewStyle().Foreground(colSignal).Bold(true)
	styleErr    = lipgloss.NewStyle().Foreground(colDanger).Bold(true)
	styleWarn   = lipgloss.NewStyle().Foreground(colCaution).Bold(true)
	styleInfo   = lipgloss.NewStyle().Foreground(colSteel)
	stylePrompt = lipgloss.NewStyle().Foreground(colSignal).Bold(true)
	styleDim    = lipgloss.NewStyle().Foreground(colDim)
	styleMuted  = lipgloss.NewStyle().Foreground(colMuted)
	styleBright = lipgloss.NewStyle().Foreground(colText).Bold(true)
	styleAccent = lipgloss.NewStyle().Foreground(colSignalHi).Bold(true)
)

// titleGradient holds per-letter colors: K O N G T R O L.
var titleGradient = []lipgloss.Color{
	"#009f82", "#24b994", "#42d6ac", "#79e4c3",
	"#79e4c3", "#42d6ac", "#24b994", "#009f82",
}

// status / map table styles
var (
	styleStatusHdr  = lipgloss.NewStyle().Foreground(colDim).Bold(true)
	styleStatusName = lipgloss.NewStyle().Foreground(colText).Bold(true)
	styleStatusUp   = lipgloss.NewStyle().Foreground(colSignal).Bold(true)
	styleStatusDown = lipgloss.NewStyle().Foreground(colDim)
	styleStatusErr  = lipgloss.NewStyle().Foreground(colDanger).Bold(true)
	styleStatusIP   = lipgloss.NewStyle().Foreground(colSteel)
	styleStatusTime = lipgloss.NewStyle().Foreground(colMuted)

	styleMapHdr      = lipgloss.NewStyle().Foreground(colDim).Bold(true)
	styleMapName     = lipgloss.NewStyle().Foreground(colText).Bold(true)
	styleMapDomain   = lipgloss.NewStyle().Foreground(colSteel)
	styleMapIP       = lipgloss.NewStyle().Foreground(colMuted)
	styleMapVia      = lipgloss.NewStyle().Foreground(colSignal).Bold(true)
	styleMapResolved = lipgloss.NewStyle().Foreground(colSignal).Bold(true)
)

// legacy color shims (older call sites still reference these)
var (
	cDim    = colDim
	cBright = colText
)
