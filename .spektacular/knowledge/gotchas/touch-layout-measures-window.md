---
tags: [board, layout, touch, mobile, playwright, safari, phone, tablet]
---

# The touch layout rule's sizes are visible-window sizes, and notch tests need viewport-fit=cover plus CDP

Two traps found while planning the layouts by screen shape (design `shadcn-duo/design.md`, spec `20261206135504-7a3fb132-layouts-by-screen-shape`).

**Measure the whole visible window on touch, not `main`.** The design's table is in window sizes: 640px wide, 400–639px tall, 640px tall, and the examples 466×678, 678×466, 669×951, 951×669 and 852×340. The phone layouts have no header row, so the header is part of the layout being chosen. If the rule measured the board area under the 60px touch header, the Duo open held sideways (951×669) would measure about 609px tall. That lands in the "phone sideways" band instead of the landscape mat the spec requires. So on touch, the rule reads the app's own box (100dvh, which follows Safari's toolbars) less the safe-area insets, and subtracts no header, banner or Reveal all border. Subtracting the border would flip the layout when Reveal all is turned on. With a mouse, the landscape mat is still chosen from `main`'s width (1600px), which the timeline's position changes.

Decide the compact phone form from layout A's card-size formula over the window, never from the fitted card size (`--fit`). Compact gives bigger cards, so deciding from them oscillates (see gotcha landscape-mat-fit-stall).

**Notch insets.**
- iOS Safari reports `env(safe-area-inset-*)` only when the viewport meta has `viewport-fit=cover`. Without it every inset is 0.
- Playwright 1.64's bundled Chromium (156) supports CDP `Emulation.setSafeAreaInsetsOverride({ insets: { left: 50 } })`, which sets the real `env()` values. Use it to check that nothing sits under a notch held sideways, through a CDP session as `touchStart` in `web/e2e/fixtures.js` already does. Send all four fields (`top`, `bottom`, `left`, `right`), zeros included. Don't fake the insets with CSS variables, which leaves the `env()` wiring untested. `.app` pads itself by the insets in every layout, and on a phone the padding shows the mat's colour (`.app.phone` has the mat background), so the edge doesn't show a white strip.
