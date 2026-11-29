package main

func drawShootingOverlay(c *Canvas, clip ClipMetadata, timecode string) {
	drawNightScene(c, 360)

	c.FillRect(0, 0, c.w, 8, Amber)
	c.Panel(42, 36, 666, 112, RGB{0x02, 0x08, 0x0B, 0xDE}, RGB{0x40, 0x5E, 0x61, 0xFF})
	c.Circle(66, 70, 8, Red)
	c.DrawText(84, 54, "REC", 3, 3, Ink)
	c.DrawText(152, 53, clip.SlateLabel(), 3, 3, Ink)
	line2 := clip.ClipID + "  /  " + clip.Camera + "  /  " + clip.Lens
	c.DrawText(152, 96, line2, 2, 3, Cyan)

	c.DrawTextCentered(900, 52, "SHOOTING", 3, 4, Muted)
	takeRoll := "TAKE " + itoa(clip.Take) + "  /  ROLL " + clip.ClipID
	c.DrawTextCentered(900, 93, takeRoll, 2, 3, RGB{0x52, 0x71, 0x74, 0xFF})

	c.Panel(1120, 36, 438, 112, RGB{0x02, 0x08, 0x0B, 0xDE}, RGB{0x40, 0x5E, 0x61, 0xFF})
	drawRate(c, 1532, 50, clip)
	c.DrawText(1144, 94, "DROP-FRAME ON", 2, 2, Amber)
	c.DrawTextRight(1532, 99, clip.Camera, 2, 3, Muted)

	drawCornerTick(c, 94, 183, 1, 1, 34)
	drawCornerTick(c, 1506, 183, -1, 1, 34)
	drawRuler(c, 566, 169, 468, RGB{0x3A, 0x5D, 0x60, 0x70})

	c.Panel(44, 648, 690, 212, RGB{0x02, 0x08, 0x0B, 0xE4}, Amber)
	label(c, 68, 672, "TIMECODE", Muted)
	c.HLine(68, 710, 692, 1, RGB{0x37, 0x55, 0x58, 0xFF})
	tcWidth := c.DrawText(68, 700, timecode, 6, 4, Ink)
	drawDFBadge(c, 68+tcWidth+14, 710)
	c.DrawText(68, 758, dropFrameNote(clip), 2, 2, Amber)
	c.DrawText(68, 789, "FRAME", 3, 3, Muted)
	c.DrawText(180, 781, frameLabel(360), 4, 4, Amber)
	c.DrawTextRight(710, 815, clip.SourceFile, 2, 2, Muted)

	c.Panel(1028, 680, 528, 180, RGB{0x02, 0x08, 0x0B, 0xE4}, Cyan)
	label(c, 1052, 700, "SHOT", Muted)
	label(c, 1218, 700, "TAKE", Muted)
	label(c, 1372, 700, "SCENE", Muted)
	c.DrawText(1052, 724, clip.Shot, 7, 4, Ink)
	c.DrawText(1218, 724, itoa(clip.Take), 7, 4, Ink)
	c.DrawText(1372, 724, clip.Scene, 7, 4, Amber)
	c.DrawText(1052, 810, clip.Project, 2, 3, Ink)
	c.DrawTextRight(1532, 810, clip.Location, 2, 2, Muted)
	c.DrawTextRight(1532, 837, "SHOT "+clip.Shot+" / CLIP "+clip.ClipID, 2, 2, Cyan)

	c.HLine(44, 1556, 874, 1, RGB{0x2C, 0x48, 0x4B, 0xFF})
	c.DrawText(44, 883, "SOURCE "+clip.SourceFile+"  /  FRAME "+frameLabel(360), 2, 2, Muted)
	c.DrawTextRight(1556, 883, clip.RateLabel()+"  /  ABS "+itoa(clip.AbsoluteFrame(360)), 2, 2, Muted)
}
