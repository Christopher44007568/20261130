package mri

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// LoadOptions supplies fallback geometry when a series.json sidecar is absent.
type LoadOptions struct {
	Title     string
	StartZMM  float64
	SpacingMM float64
}

type inputMeta struct {
	Title     string           `json:"title"`
	StartZMM  *float64         `json:"startZMM"`
	SpacingMM *float64         `json:"spacingMM"`
	Slices    []inputSliceMeta `json:"slices"`
}

type inputSliceMeta struct {
	File   string   `json:"file"`
	Number int      `json:"number"`
	ZMM    *float64 `json:"zMM"`
}

type namedFile struct {
	path   string
	name   string
	number int
}

// LoadSeries reads a directory of PNG/JPEG slices. Optional series.json can
// provide exact slice numbers and z positions; otherwise numbering is parsed
// from the filename and positions remain tied to that numbering.
func LoadSeries(dir string, opts LoadOptions) (Series, error) {
	info, err := os.Stat(dir)
	if err != nil {
		return Series{}, err
	}
	if !info.IsDir() {
		return Series{}, fmt.Errorf("%s 不是目录", dir)
	}
	if opts.SpacingMM <= 0 {
		opts.SpacingMM = 5
	}
	if opts.Title == "" {
		opts.Title = filepath.Base(dir)
	}
	meta := inputMeta{}
	metaPath := filepath.Join(dir, "series.json")
	if data, err := os.ReadFile(metaPath); err == nil {
		if err := json.Unmarshal(data, &meta); err != nil {
			return Series{}, fmt.Errorf("读取 %s: %w", metaPath, err)
		}
	} else if !os.IsNotExist(err) {
		return Series{}, err
	}
	if meta.Title != "" {
		opts.Title = meta.Title
	}
	if meta.StartZMM != nil {
		opts.StartZMM = *meta.StartZMM
	}
	if meta.SpacingMM != nil {
		opts.SpacingMM = *meta.SpacingMM
	}

	var files []namedFile
	if len(meta.Slices) > 0 {
		for i, sm := range meta.Slices {
			if sm.File == "" {
				return Series{}, fmt.Errorf("series.json 第 %d 项缺少 file", i+1)
			}
			number := sm.Number
			if number <= 0 {
				number = i + 1
			}
			files = append(files, namedFile{
				path:   filepath.Join(dir, sm.File),
				name:   sm.File,
				number: number,
			})
		}
	} else {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return Series{}, err
		}
		for _, entry := range entries {
			if entry.IsDir() || !isImageName(entry.Name()) {
				continue
			}
			files = append(files, namedFile{
				path: filepath.Join(dir, entry.Name()),
				name: entry.Name(),
			})
		}
		if len(files) == 0 {
			return Series{}, fmt.Errorf("目录 %s 中没有 PNG/JPEG 切片", dir)
		}
		sort.Slice(files, func(i, j int) bool {
			return naturalLess(files[i].name, files[j].name)
		})
		used := map[int]bool{}
		allNumbered := true
		for i := range files {
			n, ok := filenameSliceNumber(files[i].name)
			if !ok || n <= 0 || used[n] {
				allNumbered = false
				break
			}
			used[n] = true
			files[i].number = n
		}
		if !allNumbered {
			for i := range files {
				files[i].number = i + 1
			}
		}
	}
	sort.Slice(files, func(i, j int) bool {
		if files[i].number != files[j].number {
			return files[i].number < files[j].number
		}
		return naturalLess(files[i].name, files[j].name)
	})

	zValues := make([]float64, len(files))
	explicitZ := len(meta.Slices) == len(files)
	if explicitZ {
		for i, sm := range meta.Slices {
			if sm.ZMM == nil {
				explicitZ = false
				break
			}
			_ = i
		}
	}
	if explicitZ {
		// Metadata is ordered by file position; map by filename after sorting.
		byName := map[string]float64{}
		for _, sm := range meta.Slices {
			if sm.ZMM != nil {
				byName[sm.File] = *sm.ZMM
			}
		}
		for i := range files {
			zValues[i] = byName[files[i].name]
		}
	} else {
		first := files[0].number
		for i := range files {
			zValues[i] = opts.StartZMM + float64(files[i].number-first)*opts.SpacingMM
		}
	}

	series := Series{
		Title:       opts.Title,
		SpacingMM:   opts.SpacingMM,
		StartZMM:    zValues[0],
		SourceLabel: "directory",
	}
	for i, nf := range files {
		pixels, w, h, err := ReadImage(nf.path)
		if err != nil {
			return Series{}, err
		}
		if i == 0 {
			series.Width, series.Height = w, h
		}
		series.Slices = append(series.Slices, Slice{
			Number:     nf.number,
			PositionMM: zValues[i],
			SourceName: nf.name,
			Width:      w,
			Height:     h,
			Pixels:     pixels,
		})
	}
	if err := series.Validate(); err != nil {
		return Series{}, err
	}
	return series, nil
}

func isImageName(name string) bool {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".png", ".jpg", ".jpeg":
		return true
	default:
		return false
	}
}

func filenameSliceNumber(name string) (int, bool) {
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	runs := strings.FieldsFunc(stem, func(r rune) bool {
		return !unicode.IsDigit(r)
	})
	if len(runs) == 0 {
		return 0, false
	}
	n, err := strconv.Atoi(runs[len(runs)-1])
	return n, err == nil
}

func naturalLess(a, b string) bool {
	ai, bi := 0, 0
	for ai < len(a) && bi < len(b) {
		if isDigit(a[ai]) && isDigit(b[bi]) {
			aj, bj := ai, bi
			for aj < len(a) && isDigit(a[aj]) {
				aj++
			}
			for bj < len(b) && isDigit(b[bj]) {
				bj++
			}
			an := strings.TrimLeft(a[ai:aj], "0")
			bn := strings.TrimLeft(b[bi:bj], "0")
			if an == "" {
				an = "0"
			}
			if bn == "" {
				bn = "0"
			}
			if len(an) != len(bn) {
				return len(an) < len(bn)
			}
			if an != bn {
				return an < bn
			}
			ai, bi = aj, bj
			continue
		}
		if a[ai] != b[bi] {
			return a[ai] < b[bi]
		}
		ai++
		bi++
	}
	return len(a) < len(b)
}

func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}
