# lidarviz

Dependency-free LiDAR point-cloud renderer written in Go (standard library
only). It renders points carrying elevation, intensity and classification
into a three-panel triptych:

1. **True color** — terrain elevation gradient, modulated by intensity so
   high-reflectivity road markings stay visible on the road surface.
2. **Intensity** — single-channel grayscale, the view that makes lane
   markings and zebra crossings readable.
3. **Classification** — fixed discrete palette per LAS-style class code with
   an on-image legend.

## Build and run

```sh
go build -o lidarviz .

# 1. Generate the deterministic demo road scene.
./lidarviz gen -out scene.xyzic -seed 42

# 2. Render the triptych; the camera used is saved next to the PNG.
./lidarviz render -in scene.xyzic -out triptych.png \
    -width 640 -height 480 -point-size 2

# 3. Re-render with the exact same camera (pixel-identical output).
./lidarviz render -in scene.xyzic -out replay.png -cam triptych.camera.json

# Write only the default camera parameters.
./lidarviz savecam -out camera.json
```

## XYZIC point format

Plain text, one point per line: `x y z intensity class`. Lines beginning
with `#` are comments. Intensity is normalized to `[0,1]`; if every value
in a file exceeds `1` the channel is treated as raw and rescaled against
the file maximum.

## Design notes

- Each point is projected exactly once into a per-pixel fragment buffer.
  The buffer is shared by all three panels, so changing color mode can only
  change colors, never point positions.
- Solid and vegetation fragments are tracked separately per pixel.
  Vegetation in front of another surface is alpha-blended at 45% opacity
  (`vegAlpha` in `render.go`), so canopies cannot fully erase ground lines
  or road markings; lone vegetation against the sky stays 85% opaque.
- Camera parameters (eye, target, up, vertical FOV, image size) are plain
  JSON and round-trip through `SaveCamera` / `LoadCamera`.
- The 5x7 bitmap font, PNG encoding and JSON I/O all use the Go standard
  library; there are no third-party packages and no `go.sum`.

## Tests

```sh
go test ./...      # unit + end-to-end tests
go test -race ./...
```
