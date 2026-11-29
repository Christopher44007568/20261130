package main

import "math/rand"

func drawNightScene(c *Canvas, frame int) {
	c.Gradient(RGB{0x01, 0x06, 0x09, 0xFF}, RGB{0x08, 0x1B, 0x1F, 0xFF})

	rng := rand.New(rand.NewSource(14003))
	for i := 0; i < 150; i++ {
		x := rng.Intn(c.w)
		y := rng.Intn(470)
		alpha := uint8(35 + rng.Intn(100))
		c.BlendPixel(x, y, RGB{0xB4, 0xD7, 0xD4, alpha})
	}

	moonX, moonY := 1182, 168
	for _, radius := range []int{94, 72, 51, 37} {
		c.Ring(moonX, moonY, radius, 1, RGB{0x54, 0x86, 0x89, 0x2C})
	}
	c.Circle(moonX, moonY, 26, RGB{0xC8, 0xC9, 0xB2, 0xFF})
	c.Circle(moonX-7, moonY-8, 6, RGB{0xD9, 0xD9, 0xC1, 0xFF})
	c.BlendRect(0, 480, c.w, 190, RGB{0x07, 0x1C, 0x21, 0x70})

	drawSkyline(c, rng)
	drawForeground(c, frame)
	c.BlendRect(0, 714, c.w, 186, RGB{0x01, 0x05, 0x08, 0xBE})
	c.Scanlines(9, 4)
	c.Vignette(150)
}

func drawSkyline(c *Canvas, rng *rand.Rand) {
	layer := []struct {
		baseY int
		minH  int
		maxH  int
		col   RGB
		win   RGB
	}{
		{605, 80, 190, RGB{0x05, 0x16, 0x1C, 0xFF}, RGB{0x9A, 0x73, 0x41, 0x80}},
		{680, 130, 275, RGB{0x03, 0x0E, 0x13, 0xFF}, RGB{0xC8, 0x91, 0x3D, 0xB8}},
	}
	for layerIndex, skyline := range layer {
		x := -30 - layerIndex*20
		for x < c.w+30 {
			width := 38 + rng.Intn(82)
			height := skyline.minH + rng.Intn(skyline.maxH-skyline.minH+1)
			top := skyline.baseY - height
			c.FillRect(x, top, width, height+60, skyline.col)
			c.VLine(x, top, skyline.baseY+60, 1, RGB{0x16, 0x30, 0x35, 0xFF})
			if layerIndex == 1 && rng.Intn(3) == 0 {
				c.FillRect(x+width/2-1, top-18, 2, 18, skyline.col)
				c.BlendPixel(x+width/2, top-20, RGB{0xE0, 0x4B, 0x42, 0xCC})
			}
			for wy := top + 16; wy < skyline.baseY-16; wy += 13 {
				for wx := x + 9; wx < x+width-7; wx += 12 {
					if rng.Intn(100) > 22 {
						continue
					}
					col := skyline.win
					if rng.Intn(5) == 0 {
						col = RGB{0x64, 0xB5, 0xB5, 0xA0}
					}
					c.BlendRect(wx, wy, 4, 6, col)
				}
			}
			x += width + 5 + rng.Intn(15)
		}
	}
}

func drawForeground(c *Canvas, frame int) {
	parallax := (frame % 240) / 60
	c.FillRect(0, 681, c.w, 4, RGB{0x0B, 0x1E, 0x22, 0xFF})
	c.BlendRect(0, 684, c.w, 216, RGB{0x02, 0x08, 0x0B, 0xF2})
	c.HLine(0, c.w, 805, 1, RGB{0x13, 0x31, 0x37, 0xFF})
	c.HLine(0, c.w, 827, 1, RGB{0x0A, 0x21, 0x26, 0xFF})

	for x := 70; x < c.w; x += 165 {
		c.VLine(x, 807, 900, 1, RGB{0x0F, 0x2B, 0x30, 0xFF})
	}
	for x := 350; x < c.w; x += 370 {
		c.VLine(x, 690, 805, 1, RGB{0x0A, 0x1D, 0x21, 0xFF})
	}

	personX := 501 + parallax
	c.Circle(personX, 598, 25, RGB{0x01, 0x05, 0x07, 0xFF})
	c.FillRect(personX-34, 622, 68, 90, RGB{0x01, 0x05, 0x07, 0xFF})
	c.FillRect(personX-45, 700, 90, 82, RGB{0x01, 0x05, 0x07, 0xFF})
	c.Line(personX+31, 634, personX+59, 754, 2, RGB{0xB8, 0x83, 0x36, 0xA0})
	c.BlendPixel(personX+32, 636, RGB{0xF5, 0xC8, 0x69, 0xDD})

	lampX := 1326
	c.Line(lampX, 460, lampX, 681, 5, RGB{0x03, 0x0A, 0x0C, 0xFF})
	c.Line(lampX, 460, lampX+57, 430, 3, RGB{0x03, 0x0A, 0x0C, 0xFF})
	for _, radius := range []int{51, 35, 20} {
		c.Ring(lampX+61, 427, radius, 1, RGB{0xDA, 0xA0, 0x42, 0x22})
	}
	c.Circle(lampX+61, 427, 10, RGB{0xD7, 0xA1, 0x43, 0xF2})
	c.BlendRect(lampX-65, 430, 260, 4, RGB{0xB9, 0x85, 0x39, 0x2A})
}
