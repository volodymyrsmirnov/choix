---
branch: vs/choix-icon-colors-aeaa9c
states: [40, 720, 806]
retired: []
ui: true
---

A new app icon: a checkmark made of four photo cards on a graphite tile, three
grey cards and a green one, the pick. It replaces the three sunset prints with
the green badge. The artwork is now a raster image (`assets/icon/*.png`); the
generated SVGs, the Icon Composer layers and `assets/icon/build.ts` are gone,
and `task icons` only rebuilds `choix.icns` from the PNG master.

The brand mark changes with it: `frontend/src/design/assets/mark.svg` becomes
`mark.png`, a copy of `assets/icon/choix-mark.png`. Three states show it and
change: the error screen's title bar (40), the "Remove from Library" alert
replica (720) and the gallery's alert replicas (806). Nothing else changes, and
no state is added or retired.

The branch also changes the app's Folder and Focus containers
(`frontend/src/app/folder/`, `frontend/src/app/focus/FocusContainer.tsx`),
without a visible change to any state: when the active cluster leaves the grid
(its photos rejected in Focus while hide_rejected_photos is on), the cursor
moves to its nearest shown neighbour instead of the first cluster, so the list
no longer jumps to the top.
