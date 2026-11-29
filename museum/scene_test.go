package museum

import "testing"

func TestParallaxOffsetMonotonic(t *testing.T) {
	camX := 5.0
	near := ParallaxOffset(DepthForeground, camX)
	mid := ParallaxOffset(DepthMiddle, camX)
	far := ParallaxOffset(DepthBackground, camX)
	if !(far < mid && mid < near) {
		t.Fatalf("parallax order wrong: far=%d mid=%d near=%d", far, mid, near)
	}
	if ParallaxOffset(DepthMiddle, 0) != 0 {
		t.Fatal("zero camera position must produce zero offset")
	}
	// 同一层位移随相机位置线性变化且方向一致。
	if ParallaxOffset(DepthForeground, 3) <= ParallaxOffset(DepthForeground, 1) {
		t.Fatal("offset must grow with camera x")
	}
}

func TestDepthPlaneGaps(t *testing.T) {
	if DepthMiddle-DepthForeground <= 2 {
		t.Fatal("foreground/middle gap must exceed 2 world units")
	}
	if DepthBackground-DepthMiddle <= 2 {
		t.Fatal("middle/background gap must exceed 2 world units")
	}
}

func TestLayerCoverageBounds(t *testing.T) {
	layers := BuildLayers()
	if got := Coverage(layers[2]); got > 0.20 {
		t.Fatalf("foreground coverage too high: %.3f", got)
	}
	if got := Coverage(layers[0]); got < 0.20 {
		t.Fatalf("mural coverage unexpectedly low: %.3f", got)
	}
}

func TestMuralRemainsVisibleAcrossSweep(t *testing.T) {
	layers := BuildLayers()
	for _, x := range CameraSweep(24, 5) {
		if got := VisibleMural(layers, Camera{X: x}); got < 0.5 {
			t.Fatalf("mural occluded at camera x=%.2f, visible=%.3f", x, got)
		}
	}
}

func TestCompositeIsOpaqueAndOrdered(t *testing.T) {
	layers := BuildLayers()
	// 前景对焦时前景层零模糊，可精确比较像素以验证遮挡顺序。
	frame := Composite(layers, Camera{X: 0}, DepthForeground)
	for y := 0; y < FrameH; y++ {
		for x := 0; x < FrameW; x++ {
			if frame.At(x, y).A != 255 {
				t.Fatalf("transparent pixel at %d,%d", x, y)
			}
		}
	}
	// 瓷瓶在前景中心，合成结果该处必须是前景瓶色而非壁画底色。
	center := frame.At(FrameW/2, 470)
	fg := layers[2].Img.At(ParallaxPadX+FrameW/2, 470)
	if center != fg {
		t.Fatalf("foreground vase overridden: got %v want %v", center, fg)
	}
}

func TestFocusedPlaneSharpest(t *testing.T) {
	layers := BuildLayers()
	cases := map[float64]int{
		DepthBackground: 0,
		DepthMiddle:     1,
		DepthForeground: 2,
	}
	for focusZ, focused := range cases {
		energies := []float64{
			EdgeEnergy(layers[0], focusZ),
			EdgeEnergy(layers[1], focusZ),
			EdgeEnergy(layers[2], focusZ),
		}
		for i, e := range energies {
			if i != focused && e >= energies[focused] {
				t.Fatalf("focus z=%.1f: layer %d energy %.3f >= focused %.3f",
					focusZ, i, e, energies[focused])
			}
		}
	}
}

func TestBlurPreservesOpaquePixels(t *testing.T) {
	layers := BuildLayers()
	blurred := Blur(layers[2].Img, 3)
	if blurred.W != layers[2].Img.W || blurred.H != layers[2].Img.H {
		t.Fatal("blur changed dimensions")
	}
	// 完全不透明区域模糊后仍应保持不透明。
	if got := blurred.At(ParallaxPadX+FrameW/2, 470).A; got < 250 {
		t.Fatalf("opaque vase pixel lost alpha after blur: %d", got)
	}
}

func TestSweepStaysInsideParallaxMargin(t *testing.T) {
	layers := BuildLayers()
	maxOffset := 0
	for _, x := range CameraSweep(24, 5) {
		for _, l := range layers {
			o := ParallaxOffset(l.Depth, x)
			if o < 0 {
				o = -o
			}
			if o > maxOffset {
				maxOffset = o
			}
		}
	}
	if maxOffset >= ParallaxPadX {
		t.Fatalf("parallax offset %d exceeds pad %d, empty edges would show",
			maxOffset, ParallaxPadX)
	}
}
