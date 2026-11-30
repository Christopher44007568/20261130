# Virtual camera marker tracker

A self-contained Go implementation of planar tracking, camera fitting and
virtual-foreground compositing. It uses only the Go standard library.

## Run

```sh
go run ./cmd/tracker
```

The command processes `artifacts/plate/frame_*.png` and writes:

- `artifacts/plate`: the original live-action plate
- `artifacts/wireframe`: tracked markers plus the virtual-camera wireframe
- `artifacts/composite`: the shaded 3D foreground over the plate

To rebuild the deterministic demo plates first:

```sh
go run ./cmd/tracker -generate -input artifacts/plate -out artifacts
```

If the input directory is absent, the generator runs automatically. Use
`-frames` to change the demo length.

## Pipeline

- Marker detection: adaptive Otsu threshold, connected-component extraction,
  concentric-ring grouping, and symmetric bounding-box centres. This remains
  usable when an actor covers part of a target.
- Camera fitting: normalised direct-linear-transform homography, RANSAC,
  inlier refit, and homography-to-pose decomposition with a pinhole lens.
- Drift control: every accepted frame is fitted directly to the fixed world
  markers. Frame-to-frame transforms are never accumulated. A short motion
  gate rejects centroids biased by partial occlusion and extrapolates only
  while too few markers are visible.
- Shot isolation: colour-histogram change and marker-constellation consistency
  detect cuts. A cut atomically clears the pose, velocity, associations and
  shot ID before the new frame is initialised, so no matrix crosses a cut.
- Rendering: antialiased vector primitives, a 5x7 bitmap HUD, and a z-buffered
  shaded cube projected by the fitted virtual camera.

## Verify

```sh
go test ./...
go vet ./...
```

The integration test renders an occlusion and a hard cut, then checks marker
alignment, pose continuity and shot-matrix isolation.
