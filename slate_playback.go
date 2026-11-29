package main

func drawPlaybackOverlay(c *Canvas, clip ClipMetadata, timecode string) {
	drawNightScene(c, 540)

	c.FillRect(0, 0, c.w, 8, Cyan)
	c.FillRect(40, 26, 168, 38, RGB{0x04, 0x11, 0x14, 0xE8})
	c.StrokeRect(40, 26, 168, 38, 1, Cyan)
	c.DrawText(54, 38, "PLAYBACK", 2, 3, Cyan)
	c.DrawText(232, 29, clip.ClipID, 3, 4, Ink)
	c.DrawText(234, 66, clip.SourceFile+"  /  "+clip.Date, 2, 2, Muted)

	c.DrawTextRight(1552, 30, clip.SlateLabel(), 3, 3, Ink)
	topMeta := clip.Camera + "  /  " + clip.Lens + "  /  " + clip.RateLabel()
	c.DrawTextRight(1552, 63, topMeta, 2, 2, Muted)

	c.Panel(44, 130, 562, 270, RGB{0x02, 0x08, 0x0B, 0xE6}, Cyan)
	label(c, 68, 150, "PLAYBACK SLATE", Cyan)
	c.HLine(68, 582, 174, 1, RGB{0x31, 0x5C, 0x60, 0xFF})
	label(c, 68, 188, "SHOT", Muted)
	label(c, 246, 188, "SCENE", Muted)
	label(c, 402, 188, "TAKE", Muted)
	c.DrawText(68, 211, clip.Shot, 7, 4, Ink)
	c.DrawText(246, 211, clip.Scene, 7, 4, Amber)
	c.DrawText(402, 211, itoa(clip.Take), 7, 4, Ink)
	c.HLine(68, 582, 290, 1, RGB{0x31, 0x5C, 0x60, 0xFF})
	tcWidth := c.DrawText(68, 311, timecode, 3, 3, Ink)
	drawDFBadge(c, 68+tcWidth+11, 306)
	c.DrawText(326, 315, "FRAME "+frameLabel(540), 2, 2, Amber)
	c.DrawText(68, 357, "SHOT LOCK "+clip.Shot+"  /  CLIP "+clip.ClipID, 2, 2, Cyan)
	c.DrawText(68, 380, dropFrameNote(clip), 1, 2, Muted)

	c.Panel(1234, 130, 322, 114, RGB{0x02, 0x08, 0x0B, 0xE6}, Cyan)
	label(c, 1248, 145, "SHOT LOCK", Muted)
	c.DrawText(1248, 165, "SHOT "+clip.Shot, 4, 3, Cyan)
	c.DrawText(1248, 204, "CLIP "+clip.ClipID+" / TAKE "+itoa(clip.Take), 2, 2, Muted)

	drawCornerTick(c, 88, 446, 1, 1, 30)
	drawCornerTick(c, 1512, 446, -1, 1, 30)
	c.DrawTextCentered(800, 462, clip.Project+"  /  "+clip.Location, 2, 3, RGB{0x4F, 0x70, 0x73, 0xFF})

	c.FillRect(0, 742, c.w, 158, RGB{0x02, 0x07, 0x0A, 0xF2})
	c.HLine(0, c.w, 742, 1, RGB{0x89, 0x6A, 0x32, 0xFF})
	c.DrawText(48, 760, "TRANSPORT", 2, 3, Muted)
	c.DrawTextRight(1552, 760, "SAMPLE "+clip.RateLabel()+"  /  DF MARKED", 2, 2, Amber)

	c.HLine(120, 1480, 794, 4, RGB{0x24, 0x3F, 0x43, 0xFF})
	progress := 120 + 1360*540/clip.DurationFrames
	c.HLine(120, progress, 794, 4, Amber)
	c.VLine(progress, 786, 803, 2, Ink)
	c.Circle(progress, 794, 7, AmberHot)
	for i := 0; i <= 10; i++ {
		x := 120 + 136*i
		c.VLine(x, 803, 810, 1, RGB{0x2C, 0x49, 0x4C, 0xFF})
	}

	c.Ring(800, 836, 29, 3, Amber)
	c.Circle(800, 836, 23, RGB{0x05, 0x11, 0x14, 0xFF})
	c.Triangle(792, 823, 792, 849, 814, 836, Amber)
	c.DrawTextCentered(800, 872, "PLAYING", 2, 2, Muted)

	tcWidth = c.DrawText(120, 826, timecode, 4, 3, Ink)
	drawDFBadge(c, 120+tcWidth+12, 824)
	c.DrawText(120, 865, "FRAME "+frameLabel(540), 2, 3, Amber)

	c.DrawTextRight(1480, 818, "DUR "+clip.DurationTimecode(), 2, 3, Ink)
	c.DrawTextRight(1480, 843, "FRAME "+frameLabel(540)+" / "+frameLabel(clip.DurationFrames), 2, 2, Muted)
	c.DrawTextRight(1480, 868, "SHOT "+clip.Shot+" / "+clip.ClipID, 2, 2, Cyan)
}
