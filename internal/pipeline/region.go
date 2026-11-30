package pipeline

// keepLargeComponents removes noisy mask specks by retaining only 4-connected
// components whose area meets minArea. Returns a new mask and the number of
// surviving components.
func keepLargeComponents(mask []bool, w, h, minArea int) ([]bool, int) {
	seen := make([]bool, len(mask))
	out := make([]bool, len(mask))
	type pt struct{ x, y int }
	kept := 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			idx := y*w + x
			if !mask[idx] || seen[idx] {
				continue
			}
			stack := []pt{{x, y}}
			seen[idx] = true
			var members []pt
			for len(stack) > 0 {
				p := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				members = append(members, p)
				for _, n := range [4]pt{
					{p.x + 1, p.y}, {p.x - 1, p.y},
					{p.x, p.y + 1}, {p.x, p.y - 1},
				} {
					if n.x < 0 || n.y < 0 || n.x >= w || n.y >= h {
						continue
					}
					ni := n.y*w + n.x
					if mask[ni] && !seen[ni] {
						seen[ni] = true
						stack = append(stack, n)
					}
				}
			}
			if len(members) >= minArea {
				for _, p := range members {
					out[p.y*w+p.x] = true
				}
				kept++
			}
		}
	}
	return out, kept
}
