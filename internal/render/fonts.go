package render

import (
	"embed"
	"fmt"
	"image"
	"image/color"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

//go:embed fonts/*.ttf
var fontFiles embed.FS

type fontSet struct {
	latin *opentype.Font
	bold  *opentype.Font
	cjk   *opentype.Font
}

var (
	loadedFonts *fontSet
	fontsOnce   sync.Once
	fontsErr    error
)

func loadFonts() (*fontSet, error) {
	fontsOnce.Do(func() {
		read := func(name string) (*opentype.Font, error) {
			data, err := fontFiles.ReadFile("fonts/" + name)
			if err != nil {
				return nil, err
			}
			return opentype.Parse(data)
		}
		f := &fontSet{}
		if f.latin, fontsErr = read("Latin-Regular.ttf"); fontsErr != nil {
			return
		}
		if f.bold, fontsErr = read("Latin-Bold.ttf"); fontsErr != nil {
			return
		}
		f.cjk, fontsErr = read("CJK-Regular.ttf")
		loadedFonts = f
	})
	return loadedFonts, fontsErr
}

type FontStyle uint8

const (
	FontSans FontStyle = iota
	FontBold
	FontCJK
)

type Align uint8

const (
	AlignLeft Align = iota
	AlignCenter
	AlignRight
)

func (c *Canvas) face(style FontStyle, size float64) (font.Face, error) {
	key := fmt.Sprintf("%d-%.2f", style, size)
	if f, ok := c.faces[key]; ok {
		return f, nil
	}
	base := c.fonts.latin
	if style == FontBold {
		base = c.fonts.bold
	} else if style == FontCJK {
		base = c.fonts.cjk
	}
	f, err := opentype.NewFace(base, &opentype.FaceOptions{
		Size:    size,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil, err
	}
	c.faces[key] = f
	return f, nil
}

func (c *Canvas) Text(text string, x, y, size float64, style FontStyle, align Align, col color.Color) {
	face, err := c.face(style, size)
	if err != nil {
		return
	}
	width := font.MeasureString(face, text).Round()
	start := int(x)
	if align == AlignCenter {
		start -= width / 2
	} else if align == AlignRight {
		start -= width
	}
	baseline := int(y)
	d := &font.Drawer{
		Dst:  c.Img,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(start, baseline),
	}
	d.DrawString(text)
}

func (c *Canvas) TextWidth(text string, size float64, style FontStyle) float64 {
	face, err := c.face(style, size)
	if err != nil {
		return 0
	}
	return float64(font.MeasureString(face, text).Round())
}

func (c *Canvas) TextHeight(size float64) float64 {
	return size * 1.24
}
