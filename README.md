# Bronze Patina Renderer

Procedural bronze-vessel material study written with the Go standard library
only. The renderer builds one shared set of physical fields and uses them for
every output:

- `patina_thickness.png` - corrosion thickness heat map
- `base_metal.png` - unrusted cast bronze and its tooling marks
- `humidity_mask.png` - moisture-exposure mask
- `closeup.png` - raking-light detail with inscriptions and flaking patina
- `panorama.png` - seamless unwrapped cylindrical surface
- `turntable.gif` / `turntable_still.png` - animated turntable view
- `material_zones.png` - classified material map with a legend
- `coverage.txt` - measured area of every material class

The patina solver suppresses growth in inscription grooves and along crack
seams. Flaked cells expose the bronze underneath, which is rendered with a
separate metallic lobe so highlights pass through the corrosion layer.

## Run

```sh
go run .
go test ./...
```

The command writes all images to `artifacts/`. No network access, image
packages, or third-party dependencies are used.
