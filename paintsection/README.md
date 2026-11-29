# paintsection

Pure-Go (standard library only) renderer for an ancient painting cross-section
study. No third-party modules, fonts or system packages are required; the
bitmap font is embedded in `font.go`.

## Outputs

Running the program writes three PNGs into `artifacts/` (or the directory
given as the first argument):

- `01_painting_surface.png` — full painting with frame, silk weave, landscape
  pigment, varnish film, craquelure and the dashed section-cut line. The four
  dominant fissures C1..C4 are marked where they cross the cut.
- `02_cross_section_micrograph.png` — dark-field circular micrograph with the
  four physical layers, interface highlights, crack termination rings and a
  50 um scale bar.
- `03_layer_number_map.png` — miniature surface view plus the magnified
  section with numbered layer badges, a depth ruler, crack labels and a
  legend.

## Physical model (`model.go`)

Layer stack from the exposed surface inward, thickness in micrometres:

| # | Layer | Thickness | Cumulative depth |
|---|-------|-----------|------------------|
| 1 | Varnish | 30 um | 30 um |
| 2 | Upper pigment | 25 um | 55 um |
| 3 | Lower pigment | 60 um | 115 um |
| 4 | Silk support | 75 um | 190 um |

All four fissures terminate at 33..48 um, i.e. inside the upper pigment and
strictly above the 55 um support boundary. The same C1..C4 data drives the
surface markers, micrograph and layer map, so crack depth always matches the
surface image. Pigment layers are never drawn into the support.

## Run

```sh
go run .            # writes ./artifacts
go test ./...       # physical-model invariants
```
