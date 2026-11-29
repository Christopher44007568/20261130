package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	pngOut := flag.String("png", "", "render triptych to PNG file and exit (non-interactive)")
	rays := flag.Int("rays", 480, "number of azimuth rays")
	ox := flag.Float64("x", 0, "observer X (m)")
	oy := flag.Float64("y", 0, "observer Y (m)")
	eye := flag.Float64("eye", 2, "observer eye height (m)")
	view := flag.Float64("view", 4000, "initial view window width (m)")
	flag.Parse()

	if *pngOut != "" {
		v := ComputeViewshed(*ox, *oy, *eye, *rays)
		if err := renderPNG(*pngOut, v, *view, 420); err != nil {
			fmt.Fprintln(os.Stderr, "png export failed:", err)
			os.Exit(1)
		}
		fmt.Println("wrote", *pngOut)
		return
	}
	interactive(*ox, *oy, *eye, *view, *rays)
}

func interactive(ox, oy, eye, view float64, rays int) {
	restore, err := makeRaw(0)
	if err != nil {
		fmt.Fprintln(os.Stderr, "interactive terminal required; use -png out.png instead")
		os.Exit(1)
	}
	defer restore()
	fmt.Print("\x1b[?1049h\x1b[?25l")       // alt screen + hide cursor
	defer fmt.Print("\x1b[?25h\x1b[?1049h") // restore

	dirty := true
	computeMs := 0.0
	for {
		for _, k := range readKeys(0) {
			step := view / 16
			switch k {
			case 'w':
				oy += step
			case 's':
				oy -= step
			case 'a':
				ox -= step
			case 'd':
				ox += step
			case '+', '=':
				eye = eye*1.25 + 0.5
			case '-':
				eye = (eye - 0.5) / 1.25
				if eye < 0.5 {
					eye = 0.5
				}
			case 'z':
				view *= 1.25
			case 'x':
				view /= 1.25
			case 'r':
				ox, oy, eye, view = 0, 0, 2, 4000
			case 'q':
				return
			default:
				continue
			}
			dirty = true
		}

		w, h := termSize(1)
		if w < 40 || h < 16 {
			fmt.Print("\x1b[Hterminal too small")
			time.Sleep(200 * time.Millisecond)
			continue
		}
		if dirty {
			start := time.Now()
			v := ComputeViewshed(ox, oy, eye, rays)
			computeMs = float64(time.Since(start).Microseconds()) / 1000
			frame := renderTerm(v, view, w, h, computeMs)
			fmt.Print("\x1b[H", frame)
			dirty = false
		}
		time.Sleep(16 * time.Millisecond)
	}
}
