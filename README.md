# Northbank — Urban Massing Lab

An interactive, dependency-free city extrusion study written in Go. Building
footprints are cleaned and extruded into a low / medium / high-detail urban
model, with block-level LOD, detailed roofs, and retained height anomalies.

## Run

```sh
go run . -addr :8080
```

Open <http://localhost:8080>. The only runtime dependencies are the Go standard
library and a browser with WebGL.

```sh
go test ./...
```

## What it does

- **Height trust boundary** (`internal/city/clean.go`): rejects non-finite and
  non-positive heights, computes a robust median/MAD ceiling, checks each
  building against its nearest neighbours, and winsorises outliers. Invalid
  buildings receive a local-median fallback instead of being removed.
- **Block LOD** (`internal/city/lod.go`): every block receives one detail tier
  from its camera distance and orbit range, with hysteresis to avoid threshold
  flicker. The browser mirrors the Go policy at interactive frame rate.
- **Three render tiers**: low uses capped massing boxes; medium adds parapets,
  gable and hip roofs; high adds roof plant, masts, facade bands, and a
  procedural window grid.
- **Anomaly treatment**: flagged buildings are tinted orange and keep their
  sanitized geometry. Selecting an anomaly row focuses the camera without
  hiding it.
- **Correct ground contact**: solids and footprint outlines share one
  depth-tested WebGL scene. A small polygon offset keeps fills from z-fighting
  while outline depth remains valid at every camera pitch.

## API

`GET /api/city` returns blocks, cleaned buildings, raw and sanitized heights,
anomaly reasons, cleaning statistics, and the LOD policy. `GET /healthz` is a
small liveness endpoint.

## Keyboard and pointer

- Drag to orbit, scroll to zoom.
- Use the pitch slider to inspect foundations at low angles.
- `1`, `2`, `3` force low, medium, or high LOD; `A` restores distance-adaptive
  mode; `R` resets the camera.

Deep links accept `?lod=auto|0|1|2`, plus `pitch`, `yaw`, `distance`, `x`, `y`,
and `z` for reproducible views.
