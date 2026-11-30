package render

import (
	"strings"
	"testing"

	"roadtrace/internal/route"
)

func TestSceneRendersFourFramesAndSpeedBand(t *testing.T) {
	track := route.NewTrack(route.DefaultRoute())
	html := New(track).SceneHTML(1.2)
	if count := strings.Count(html, `<svg class="frame-svg"`); count != 4 {
		t.Fatalf("got %d frame SVGs, want 4", count)
	}
	for _, label := range []string{"FRAME 01", "FRAME 02", "FRAME 03", "FRAME 04"} {
		if !strings.Contains(html, label) {
			t.Fatalf("missing %s", label)
		}
	}
	for _, label := range []string{"ROUTE SPEED BAND", "ROUTE CURSOR", "TIRE GAP", "CHASSIS"} {
		if !strings.Contains(html, label) {
			t.Fatalf("missing %s", label)
		}
	}
	if !strings.Contains(html, `data-time="1.2000"`) {
		t.Fatal("route cursor timestamp is not the same base time as the frames")
	}
}

func TestSpeedColourBandCoversProfile(t *testing.T) {
	slow := speedColor(route.MinSpeed)
	fast := speedColor(route.MaxSpeed)
	if slow == fast {
		t.Fatalf("speed palette is flat: %s", slow)
	}
	if !strings.HasPrefix(slow, "#") || !strings.HasPrefix(fast, "#") {
		t.Fatalf("invalid colours: %s %s", slow, fast)
	}
}
