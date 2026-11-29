package main

func drawStartSlate(c *Canvas, clip ClipMetadata, timecode string) {
	c.Gradient(RGB{0x01, 0x04, 0x07, 0xFF}, RGB{0x06, 0x14, 0x16, 0xFF})
	for x := -200; x < c.w+200; x += 96 {
		c.Line(x, 0, x+210, c.h, 1, RGB{0x13, 0x2A, 0x2D, 0x1A})
	}
	for y := 160; y < c.h; y += 96 {
		c.HLine(0, c.w, y, 1, RGB{0x11, 0x27, 0x2A, 0x18})
	}
	c.BlendRect(0, 0, c.w, 80, RGB{0x00, 0x00, 0x00, 0x70})

	drawTopHeader(c, clip, "")

	const (
		boardX = 96
		boardY = 72
		boardW = 1408
		boardH = 750
	)
	c.Panel(boardX, boardY, boardW, boardH, RGB{0x04, 0x0D, 0x10, 0xEE}, Amber)

	const clapperH = 88
	c.FillRect(boardX+2, boardY+2, boardW-4, clapperH, Black)
	c.DiagonalStripes(boardX+3, boardY+3, boardW-6, clapperH-5, 27,
		RGB{0xE9, 0xE6, 0xD5, 0xFF}, RGB{0x08, 0x0B, 0x0B, 0xFF})
	c.HLine(boardX+2, boardX+boardW-2, boardY+clapperH+1, 3, Amber)
	c.Circle(boardX+28, boardY+clapperH+14, 10, Black)
	c.Circle(boardX+28, boardY+clapperH+14, 6, Amber)
	c.Circle(boardX+boardW-28, boardY+clapperH+14, 10, Black)
	c.Circle(boardX+boardW-28, boardY+clapperH+14, 6, Amber)

	label(c, 160, 184, "SCENE", Muted)
	label(c, 520, 184, "SHOT", Muted)
	label(c, 850, 184, "TAKE", Muted)
	c.DrawText(160, 208, clip.Scene, 15, 4, Amber)
	c.DrawText(520, 208, clip.Shot, 15, 4, Ink)
	c.DrawText(850, 208, itoa(clip.Take), 15, 4, Ink)
	c.VLine(470, 190, 306, 1, RGB{0x2B, 0x47, 0x4A, 0xFF})
	c.VLine(800, 190, 306, 1, RGB{0x2B, 0x47, 0x4A, 0xFF})

	drawRate(c, 1424, 196, clip)
	label(c, 1210, 242, "SHOOTING RATE", Muted)
	c.DrawTextRight(1424, 264, "DROP-FRAME", 2, 3, Amber)
	if clip.DropFrame {
		c.DrawTextRight(1424, 288, "SEMICOLON = DF", 2, 3, RGB{0xC7, 0x99, 0x3B, 0xFF})
	}

	c.HLine(160, 1438, 328, 1, RGB{0x38, 0x53, 0x55, 0xFF})
	drawInfoRow(c, 160, 348, "PRODUCTION", clip.Project, Ink)
	drawInfoRow(c, 748, 348, "CAMERA", clip.Camera, Ink)
	drawInfoRow(c, 160, 424, "DIRECTOR", clip.Director, Ink)
	drawInfoRow(c, 748, 424, "LENS", clip.Lens, Ink)
	drawInfoRow(c, 160, 500, "LOCATION", clip.Location, Ink)
	drawInfoRow(c, 748, 500, "DATE", clip.Date, Ink)

	c.HLine(160, 1438, 610, 1, RGB{0x38, 0x53, 0x55, 0xFF})
	label(c, 160, 632, "TIMECODE", Muted)
	tcWidth := c.DrawText(160, 658, timecode, 7, 4, Ink)
	drawDFBadge(c, 160+tcWidth+18, 664)
	c.DrawText(160, 722, dropFrameNote(clip), 2, 3, Amber)
	c.DrawText(160, 746, "FRAME 0 = START OF SOURCE CLIP", 2, 3, Muted)

	label(c, 1180, 632, "CLIP FRAME", Muted)
	c.DrawText(1178, 658, frameLabel(0), 9, 4, Amber)
	c.DrawTextRight(1438, 728, timecode+"  /  ABS "+itoa(clip.StartAbsoluteFrame), 2, 3, Muted)

	drawSourceFooter(c, clip, timecode, 0)
}

func drawInfoRow(c *Canvas, x, y int, caption, value string, valueColor RGB) {
	label(c, x, y, caption, Muted)
	c.DrawText(x, y+24, value, 4, 2, valueColor)
}

func dropFrameNote(clip ClipMetadata) string {
	if clip.DropFrame {
		return "DROP-FRAME TIMECODE / " + clip.FPSLabel() + " FPS / DF MARKED"
	}
	return "NON-DROP TIMECODE / " + clip.FPSLabel() + " FPS"
}
