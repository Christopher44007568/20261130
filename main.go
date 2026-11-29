// Command scrollunwrap flattens a long-scroll artwork mounted on a curved
// surface into a distortion-controlled UV map, keeps annotation anchors
// (inscriptions, seals, creases) registered, and renders overview, crease
// detail and multi-view outputs. Pure Go standard library only.
package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	if err := os.MkdirAll("out", 0o755); err != nil {
		return err
	}

	surf := NewScrollSurface()
	mesh := BuildMesh(surf, 160, 48)
	flat := Unwrap(mesh)

	anchors := DefaultAnchors()
	PlaceAnchors(flat, anchors)

	for _, line := range CheckTextOrder(anchors) {
		fmt.Println(line)
	}
	PrintStretchReport(flat)

	if err := RenderOverview(flat, anchors, "out/scroll_unwrap.png"); err != nil {
		return err
	}
	if err := RenderCreaseDetail(flat, anchors, "out/crease_detail.png"); err != nil {
		return err
	}
	if err := RenderMultiView(mesh, anchors, "out/views.svg"); err != nil {
		return err
	}
	if err := RenderMultiViewPNG(mesh, anchors, "out/views.png"); err != nil {
		return err
	}
	fmt.Println("wrote out/scroll_unwrap.png, out/crease_detail.png, out/views.svg, out/views.png")
	return nil
}
