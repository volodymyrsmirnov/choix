# choix app icon

A checkmark made of four photo cards on a graphite tile: three grey cards, the
near-identical shots, and a green one, the pick. The green is close to the
UI's pick colour, `oklch(0.72 0.18 145)`, and the tile is the UI's graphite.

The artwork is a raster image. Edit the PNGs, then run `task icons` to rebuild
`choix.icns` (macOS `sips` and `iconutil` only; nothing to install).

| File | Use it for |
|---|---|
| `choix-glyph.png` | The artwork alone on a transparent 1024 × 1024 canvas, no tile. The source for a recomposition, and the foreground layer for Xcode's Icon Composer (macOS 26) over a graphite fill. |
| `choix-icon.png` | The macOS icon master: the tile at 824 px on a 1024 canvas, with a drop shadow. `task icons` builds `choix.icns` from it. |
| `choix.icns` | The app bundle's icon (`CFBundleIconFile`), 16 to 1024 px. |
| `choix-mark.png` | The tile filling its canvas, 256 px, no shadow. The app's brand mark (`BrandMark`) uses a copy, `frontend/src/design/assets/mark.png`, which a test keeps byte-identical to this file. |
