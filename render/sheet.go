package render

import (
	"image"
	"image/draw"

	"siteanim/engine"
	"siteanim/schedule"
)

// PhaseLabel is the short ASCII caption rendered under a phase color block.
var PhaseLabel = map[schedule.Phase]string{
	schedule.PhaseFoundation:     "FOUNDATION",
	schedule.PhaseSubstructure:   "SUBSTRUCTURE",
	schedule.PhaseSuperstructure: "SUPERSTRUCTURE",
	schedule.PhaseTopping:        "TOPPING",
}

// SheetConfig controls the 2x2 thumbnail contact sheet.
type SheetConfig struct {
	ThumbW      int
	ThumbH      int
	Gap         int
	LegendH     int
	LabelScale  int
	ThumbMargin int
	TagH        int
}

// DefaultSheetConfig returns sizes that fit a single documentation image.
func DefaultSheetConfig() SheetConfig {
	return SheetConfig{
		ThumbW:      380,
		ThumbH:      280,
		Gap:         16,
		LegendH:     64,
		LabelScale:  2,
		ThumbMargin: 24,
		TagH:        20,
	}
}

// SheetSize reports the total contact sheet dimensions.
func (cfg SheetConfig) SheetSize() (int, int) {
	w := cfg.ThumbW*2 + cfg.Gap*3
	h := (cfg.ThumbH+cfg.TagH)*2 + cfg.Gap*3 + cfg.LegendH
	return w, h
}

// ContactSheet renders the four phase-end frames in a 2x2 grid and appends
// the phase color-block legend beneath them.
func ContactSheet(r *Renderer, frames []engine.Frame, s *schedule.Schedule, cfg SheetConfig) *Canvas {
	if len(frames) != 4 {
		panic("contact sheet requires exactly four phase frames")
	}
	w, h := cfg.SheetSize()
	sheet := NewCanvas(w, h)
	sheet.Fill(r.Pal.Background)

	phases := schedule.Phases()
	thumbRenderer := NewRenderer(s, cfg.ThumbW, cfg.ThumbH, cfg.ThumbMargin)
	for idx, f := range frames {
		col := idx % 2
		row := idx / 2
		ox := cfg.Gap + col*(cfg.ThumbW+cfg.Gap)
		oy := cfg.Gap + row*(cfg.ThumbH+cfg.TagH+cfg.Gap)
		thumb := thumbRenderer.Frame(f, cfg.ThumbW, cfg.ThumbH, PhaseLabel[phases[idx]])
		draw.Draw(sheet.Img,
			image.Rect(ox, oy, ox+cfg.ThumbW, oy+cfg.ThumbH),
			thumb.Img, image.Point{}, draw.Src)
		r.drawPhaseTag(sheet, ox+8, oy+cfg.ThumbH+3, phases[idx])
	}

	r.drawLegend(sheet, cfg)
	return sheet
}

// drawPhaseTag places a small phase color block with its caption below a
// thumbnail, so each of the four stages is identifiable at a glance.
func (r *Renderer) drawPhaseTag(c *Canvas, x, y int, p schedule.Phase) {
	blockW, blockH := 14, 14
	c.Rect(x+10, y, blockW, blockH, r.Pal.Edge)
	c.Rect(x+11, y+1, blockW-2, blockH-2, r.Pal.Phase[p])
	c.DrawText(x+10+blockW+8, y+2, 2, PhaseLabel[p], r.Pal.Text)
}

// drawLegend draws one color block per phase across the bottom panel.
func (r *Renderer) drawLegend(c *Canvas, cfg SheetConfig) {
	y0 := (cfg.ThumbH+cfg.TagH)*2 + cfg.Gap*2
	c.Rect(cfg.Gap, y0, c.Width()-cfg.Gap*2, cfg.LegendH, r.Pal.Panel)

	phases := schedule.Phases()
	blockW, blockH := 18, 18
	cursor := cfg.Gap * 2
	for _, p := range phases {
		c.Rect(cursor, y0+12, blockW, blockH, r.Pal.Edge)
		c.Rect(cursor+1, y0+13, blockW-2, blockH-2, r.Pal.Phase[p])
		c.DrawText(cursor+blockW+8, y0+16, cfg.LabelScale, PhaseLabel[p], r.Pal.Text)
		cursor += blockW + 12 + TextWidth(PhaseLabel[p], cfg.LabelScale) + cfg.Gap*2
	}

	hint := "BLOCK COLOR = COMPONENT PHASE"
	c.DrawText(cfg.Gap*2, y0+42, 2, hint, r.Pal.Text)
}
