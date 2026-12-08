# UI screens tape for hue-tui - renders the key screens to PNGs for visual
# review (layout, colors, truncation, alignment). Run via: make ui-shots
# PNGs land in build/screens/ (git-ignored); the GIF is a byproduct.
#
# Navigation sequences are proven in demo/demo.tape (room/light row order:
# Bedroom(0) BedsideL(1) BedsideR(2) CeilingL(3) Kitchen(4) MainL(5)
# UnderCab(6) LivingRoom(7) AccentStrip(8) CeilingLight(9) ...).
# Sleep values reuse demo.tape's proven timings.

Output build/screens/session.gif

Set FontSize 14
Set Width 1200
Set Height 700
Set Theme "Catppuccin Mocha"
Set Padding 20
Set TypingSpeed 50ms
Set Shell "bash"
# Font: unpinned on purpose (measured 2026-12-07, A/B byte-compared renders).
# Explicit FontFamily pins proved unreliable against this host's font set:
# TTF pins resolve to a decorative fallback face, OTF-only pins fall through
# to the monospace generic, and pinned families rasterize blank at >=28px.
# The default fallback chain renders legibly with terminal-like metrics, so
# screens stay judgeable. Known cosmetic gap in the fallback: arrow glyphs
# in the help bar render blank (font coverage, not a TUI defect). Re-pin only
# against a font set verified to resolve cleanly at the tape's font size.

# --- 01 main: rooms + lights overview (fresh launch) ------------------
Type "./hue --demo"
Enter
Sleep 2500ms
Screenshot build/screens/01-main.png

# --- 02 light row focused (selection highlight) ------------------------
Down
Sleep 400ms
Screenshot build/screens/02-light-focused.png

# Back to the Bedroom header, then to Living Room's Ceiling Light
# (proven color-temp-capable in demo.tape).
Up
Sleep 200ms
Down
Sleep 150ms
Down
Sleep 150ms
Down
Sleep 150ms
Down
Sleep 150ms
Down
Sleep 150ms
Down
Sleep 150ms
Down
Sleep 400ms
Down
Sleep 200ms
Down
Sleep 400ms

# --- 03 color controls on a color-capable light -------------------------
Type "w"
Sleep 400ms
Screenshot build/screens/03-color-controls.png

# --- 04 scenes modal ----------------------------------------------------
Type "s"
Sleep 800ms
Screenshot build/screens/04-scenes.png
Escape
Sleep 400ms

# --- 05/06 automations viewer (the fork's flagship screen) --------------
Type "t"
Sleep 800ms
Screenshot build/screens/05-automations.png
Down
Sleep 400ms
Screenshot build/screens/06-automations-selected.png
Escape
Sleep 400ms

# --- 07 controls viewer --------------------------------------------------
Type "C"
Sleep 800ms
Screenshot build/screens/07-controls.png
Escape
Sleep 400ms

# --- 08 search/filter active ---------------------------------------------
Type "/"
Sleep 300ms
Type "floor"
Sleep 600ms
Screenshot build/screens/08-search.png
Escape
Sleep 400ms

# --- 09 create-automation form -------------------------------------------
# The form is reachable only INSIDE the automations modal (demo.tape's proven
# sequence: t then a). Pressing a from the main view mutates light state
# instead - measured 2026-12-07 when this shot captured a toggled Bedroom.
Type "t"
Sleep 800ms
Type "a"
Sleep 500ms
Screenshot build/screens/09-create-automation.png
Escape
Sleep 400ms
Escape
Sleep 400ms

# Quit
Type "q"
Sleep 300ms
