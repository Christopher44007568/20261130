# 20261130

Repository initialized for 20261130.

## scrollunwrap — 长卷文物曲面展开与标注锚点

Pure Go (standard library only, no external components). Builds with
`go build ./...`, runs with `go run .`, outputs into `out/`.

### Pipeline

- `surface.go` — parametric scroll surface: a deformed cylinder
  (extruded planar curve, exactly developable) sampled into a grid
  mesh; first fundamental form (E, F, G) for stretch analysis.
- `unwrap.go` — UV seams and flattening. The sheet is cut along a seam
  column into two charts; each chart is unfolded isometrically by
  hinge-rotating triangles (BFS from a root triangle) so every triangle
  keeps its true 3D edge lengths. Charts are laid side by side with a
  gap; seam vertices exist in both charts.
- `anchors.go` — annotation anchors (题跋 inscriptions, 印章 seals,
  折痕 creases) bound to surface (u, v). Seals and inscriptions get a
  conformal local frame from the polar decomposition of the UV
  Jacobian: pure rotation + one uniform scale, so seals stay square and
  are never stretched into ellipses. `CheckTextOrder` verifies the
  unwrapped inscription columns keep the original right-to-left reading
  order across the seam.
- `render.go` / `font.go` — raster renderers (built-in 5x7 bitmap font,
  no font files): `out/scroll_unwrap.png` (full scroll, both UV charts,
  seam in red) and `out/crease_detail.png` (zoomed crease crop).
- `svg.go` / `views_png.go` — multi-view sheet (front / side / top /
  oblique orthographic projections of the curved surface with anchors):
  `out/views.svg` and `out/views.png`.

### Verification

The run prints a reading-order table (PASS when unwrapped order matches
the original) and a stretch report; hinge unfolding is isometric, so
edge-length and angle errors are at float precision (~1e-14).
