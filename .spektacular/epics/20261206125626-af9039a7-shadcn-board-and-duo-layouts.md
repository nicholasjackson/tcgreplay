---
created_date: "2026-12-06"
document_status: draft
spec: 20261206125626-af9039a7-shadcn-board-and-duo-layouts
specs:
    - name: 20261206125626-af9039a7-shadcn-board-and-duo-layouts
      depends_on: []
    - name: 20261206135504-8c5d0aa4-interface-restyle
      depends_on:
        - 20261206125626-af9039a7-shadcn-board-and-duo-layouts
    - name: 20261206135504-7a3fb132-layouts-by-screen-shape
      depends_on:
        - 20261206125626-af9039a7-shadcn-board-and-duo-layouts
        - 20261206135504-8c5d0aa4-interface-restyle
---

# Epic: 20261206125626-af9039a7-shadcn-board-and-duo-layouts

## Overview

Rebuild the board's buttons, menus, panels, dialogs and timeline from a standard component library, in the board's own Studio colour scheme, and have the board choose its layout from the shape and size of the screen. Today the iPhone Duo open runs past the edge of its screen with small cards, and folded and held sideways it shows a notice instead of the board. Afterwards, the Duo (open or folded, upright or sideways), iPads and iPhones get boards that use their whole screen with large cards; players with a mouse get the new look with their layouts unchanged. Built to the design document shadcn-duo/design.md, in three specs: the foundation and header, then the rest of the interface, then the layouts by screen shape.

## Specs

| # | Spec | Scope |
|---|---|---|
| 1 | 20261206125626-af9039a7-shadcn-board-and-duo-layouts | The component library in the build, in Studio colours and fonts, with the header rebuilt as its first part. |
| 2 | 20261206135504-8c5d0aa4-interface-restyle | Every other interface part rebuilt from the component library, with touch-sized controls. |
| 3 | 20261206135504-7a3fb132-layouts-by-screen-shape | The board picks its layout from the screen's shape and size: the Duo open and folded, both ways up, and the timeline sheet on tablets. |
