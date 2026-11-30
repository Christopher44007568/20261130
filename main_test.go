package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCmdGenRenderSaveCam(t *testing.T) {
	dir := t.TempDir()
	cloud := filepath.Join(dir, "scene.xyzic")
	pngPath := filepath.Join(dir, "triptych.png")
	camJSON := filepath.Join(dir, "camera.json")

	if err := cmdGen([]string{"-out", cloud, "-seed", "3"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdSaveCam([]string{"-out", camJSON, "-width", "320", "-height", "240"}); err != nil {
		t.Fatal(err)
	}
	if err := cmdRender([]string{
		"-in", cloud, "-out", pngPath,
		"-cam", camJSON, "-width", "320", "-height", "240", "-point-size", "1",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(pngPath); err != nil {
		t.Fatalf("missing output PNG: %v", err)
	}
	sibling := filepath.Join(dir, "triptych.camera.json")
	if _, err := os.Stat(sibling); err != nil {
		t.Fatalf("camera sidecar not written: %v", err)
	}
}

func TestCmdRenderDefaultCamera(t *testing.T) {
	dir := t.TempDir()
	cloud := filepath.Join(dir, "scene.xyzic")
	if err := cmdGen([]string{"-out", cloud}); err != nil {
		t.Fatal(err)
	}
	pngPath := filepath.Join(dir, "out.png")
	if err := cmdRender([]string{"-in", cloud, "-out", pngPath,
		"-width", "160", "-height", "120"}); err != nil {
		t.Fatal(err)
	}
}

func TestCmdRenderMissingInput(t *testing.T) {
	err := cmdRender([]string{"-in", filepath.Join(t.TempDir(), "nope.xyzic"),
		"-out", filepath.Join(t.TempDir(), "x.png")})
	if err == nil {
		t.Fatal("missing input must fail")
	}
}

func TestCameraSiblingPath(t *testing.T) {
	cases := map[string]string{
		"triptych.png":         "triptych.camera.json",
		"out/render.png":       "out/render.camera.json",
		"archive/image":        "archive/image.camera.json",
		"/tmp/a.b/final.2.png": "/tmp/a.b/final.2.camera.json",
	}
	for in, want := range cases {
		if got := cameraSiblingPath(in); got != want {
			t.Fatalf("cameraSiblingPath(%q) = %q, want %q", in, got, want)
		}
	}
}
