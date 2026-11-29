package main

import (
	"fmt"
	"strconv"
	"strings"
)

func label(c *Canvas, x, y int, text string, col RGB) {
	c.DrawText(x, y, text, 2, 3, col)
}

func frameLabel(frame int) string {
	return fmt.Sprintf("%06d", frame)
}

func itoa(value int) string {
	return strconv.Itoa(value)
}

func drawDFBadge(c *Canvas, x, y int) int {
	width := TextWidth("DF", 2, 2) + 18
	height := 30
	c.FillRect(x, y, width, height, Amber)
	c.DrawText(x+9, y+8, "DF", 2, 2, Black)
	return width
}

func drawChip(c *Canvas, x, y int, text string, fill, border RGB) int {
	width := TextWidth(text, 2, 2) + 24
	height := 32
	c.FillRect(x, y, width, height, fill)
	c.StrokeRect(x, y, width, height, 1, border)
	c.DrawText(x+12, y+9, text, 2, 2, Ink)
	return width
}

func drawRate(c *Canvas, right, y int, clip ClipMetadata) {
	text := clip.FPSLabel()
	if clip.DropFrame {
		text += " DF"
	}
	c.DrawTextRight(right, y, text, 4, 3, Amber)
}

func drawTopHeader(c *Canvas, clip ClipMetadata, state string) {
	c.FillRect(0, 0, c.w, 6, Amber)
	c.DrawText(48, 28, "PRODUCTION SLATE", 3, 4, Ink)
	right := clip.ClipID + "  /  " + clip.SourceFile
	c.DrawTextRight(c.w-48, 31, right, 2, 3, Muted)
	if state != "" {
		c.DrawTextRight(c.w-48, 56, state, 1, 2, Amber)
	}
}

func drawSourceFooter(c *Canvas, clip ClipMetadata, timecode string, frame int) {
	c.HLine(48, c.w-48, 850, 1, RGB{0x2D, 0x48, 0x4A, 0xFF})
	c.DrawText(48, 868, clip.SlateLabel(), 2, 3, Muted)
	right := strings.ToUpper(timecode) + "  /  FRAME " + frameLabel(frame)
	c.DrawTextRight(c.w-48, 868, right, 2, 3, Muted)
}

func drawCornerTick(c *Canvas, x, y, sx, sy, length int) {
	col := RGB{0x47, 0x70, 0x73, 0xCC}
	if sx < 0 {
		c.HLine(x-length, x, y, 1, col)
	} else {
		c.HLine(x, x+length, y, 1, col)
	}
	if sy < 0 {
		c.VLine(x, y-length, y, 1, col)
	} else {
		c.VLine(x, y, y+length, 1, col)
	}
}

func drawRuler(c *Canvas, x, y, width int, col RGB) {
	c.HLine(x, x+width, y, 1, col)
	for i := 0; i <= width; i += 10 {
		height := 4
		if i%50 == 0 {
			height = 9
		}
		c.VLine(x+i, y+1, y+1+height, 1, col)
	}
}
