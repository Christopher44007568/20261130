package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash/crc32"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

const (
	renderWidth  = 1600
	renderHeight = 900
	softwareName = "slateboard / Go standard library"
)

type RenderSpec struct {
	State  string
	Title  string
	File   string
	Offset int
}

type ManifestClip struct {
	Project            string `json:"project"`
	ClipID             string `json:"clip_id"`
	SourceFile         string `json:"source_file"`
	Scene              string `json:"scene"`
	Shot               string `json:"shot"`
	Take               int    `json:"take"`
	Camera             string `json:"camera"`
	Director           string `json:"director"`
	Date               string `json:"date"`
	Location           string `json:"location"`
	Lens               string `json:"lens"`
	FPSNumerator       int    `json:"fps_num"`
	FPSDenominator     int    `json:"fps_den"`
	DropFrame          bool   `json:"drop_frame"`
	StartTimecode      string `json:"start_timecode"`
	StartAbsoluteFrame int    `json:"start_absolute_frame"`
	DurationFrames     int    `json:"duration_frames"`
}

type RenderRecord struct {
	State            string            `json:"state"`
	File             string            `json:"file"`
	FrameNumber      int               `json:"frame_number"`
	Timecode         string            `json:"timecode"`
	Scene            string            `json:"scene"`
	Shot             string            `json:"shot"`
	Take             int               `json:"take"`
	ClipID           string            `json:"clip_id"`
	DropFrame        bool              `json:"drop_frame"`
	Bytes            int               `json:"bytes"`
	SHA256           string            `json:"sha256"`
	EmbeddedMetadata map[string]string `json:"embedded_metadata"`
}

type Manifest struct {
	Generator       string         `json:"generator"`
	MetadataVersion string         `json:"metadata_version"`
	OutputDir       string         `json:"output_dir"`
	Clip            ManifestClip   `json:"clip"`
	Renders         []RenderRecord `json:"renders"`
}

func DefaultRenderSpecs() []RenderSpec {
	return []RenderSpec{
		{State: "slate_start", Title: "START SLATE", File: "01_slate_start.png", Offset: 0},
		{State: "shooting", Title: "SHOOTING", File: "02_shooting.png", Offset: 360},
		{State: "playback", Title: "PLAYBACK", File: "03_playback.png", Offset: 540},
	}
}

func RenderSet(clip ClipMetadata, outputDir string) (Manifest, error) {
	if err := clip.Validate(); err != nil {
		return Manifest{}, err
	}
	manifest := Manifest{
		Generator:       softwareName,
		MetadataVersion: strconv.Itoa(clip.SchemaVersion),
		OutputDir:       filepath.ToSlash(filepath.Clean(outputDir)),
		Clip: ManifestClip{
			Project: clip.Project, ClipID: clip.ClipID, SourceFile: clip.SourceFile,
			Scene: clip.Scene, Shot: clip.Shot, Take: clip.Take, Camera: clip.Camera,
			Director: clip.Director, Date: clip.Date, Location: clip.Location,
			Lens: clip.Lens, FPSNumerator: clip.FPSNumerator, FPSDenominator: clip.FPSDenominator,
			DropFrame: clip.DropFrame, StartTimecode: clip.StartTimecode,
			StartAbsoluteFrame: clip.StartAbsoluteFrame, DurationFrames: clip.DurationFrames,
		},
	}

	for _, spec := range DefaultRenderSpecs() {
		if spec.Offset >= clip.DurationFrames {
			return Manifest{}, fmt.Errorf("%s frame %d is beyond clip duration %d",
				spec.State, spec.Offset, clip.DurationFrames)
		}
		timecode, err := clip.TimecodeAt(spec.Offset)
		if err != nil {
			return Manifest{}, err
		}
		canvas := NewCanvas(renderWidth, renderHeight)
		if err := drawRenderState(canvas, clip, spec, timecode); err != nil {
			return Manifest{}, err
		}
		metadata := embeddedMetadata(clip, spec, timecode)
		pngBytes, err := EncodePNGWithText(canvas.Image(), metadata)
		if err != nil {
			return Manifest{}, fmt.Errorf("encode %s: %w", spec.State, err)
		}
		path := filepath.Join(outputDir, spec.File)
		if err := os.WriteFile(path, pngBytes, 0o644); err != nil {
			return Manifest{}, fmt.Errorf("write %s: %w", spec.File, err)
		}
		digest := sha256.Sum256(pngBytes)
		manifest.Renders = append(manifest.Renders, RenderRecord{
			State: spec.State, File: filepath.ToSlash(path), FrameNumber: spec.Offset,
			Timecode: timecode, Scene: clip.Scene, Shot: clip.Shot, Take: clip.Take,
			ClipID: clip.ClipID, DropFrame: clip.DropFrame, Bytes: len(pngBytes),
			SHA256: hex.EncodeToString(digest[:]), EmbeddedMetadata: metadata,
		})
	}
	return manifest, nil
}

func drawRenderState(c *Canvas, clip ClipMetadata, spec RenderSpec, timecode string) error {
	switch spec.State {
	case "slate_start":
		drawStartSlate(c, clip, timecode)
	case "shooting":
		drawShootingOverlay(c, clip, timecode)
	case "playback":
		drawPlaybackOverlay(c, clip, timecode)
	default:
		return fmt.Errorf("unknown render state %q", spec.State)
	}
	return nil
}

func WriteManifest(path string, manifest Manifest) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("encode manifest: %w", err)
	}
	data = append(data, '\n')
	return os.WriteFile(path, data, 0o644)
}

func embeddedMetadata(clip ClipMetadata, spec RenderSpec, timecode string) map[string]string {
	slate := clip.SlateLabel()
	return map[string]string{
		"AbsoluteFrame":    strconv.Itoa(clip.AbsoluteFrame(spec.Offset)),
		"Camera":           clip.Camera,
		"ClipID":           clip.ClipID,
		"Date":             clip.Date,
		"Description":      "Production slate overlay raster rendered from clip metadata",
		"Director":         clip.Director,
		"DropFrame":        strconv.FormatBool(clip.DropFrame),
		"DurationFrames":   strconv.Itoa(clip.DurationFrames),
		"DurationTimecode": clip.DurationTimecode(),
		"FPS":              clip.FPSLabel(),
		"FrameNumber":      strconv.Itoa(spec.Offset),
		"Lens":             clip.Lens,
		"Location":         clip.Location,
		"MetadataVersion":  strconv.Itoa(clip.SchemaVersion),
		"Project":          clip.Project,
		"Rate":             clip.RateLabel(),
		"RenderState":      spec.State,
		"Scene":            clip.Scene,
		"Shot":             clip.Shot,
		"Slate":            slate,
		"Software":         softwareName,
		"SourceFile":       clip.SourceFile,
		"StartTimecode":    clip.StartTimecode,
		"Take":             strconv.Itoa(clip.Take),
		"Timecode":         timecode,
		"Title":            slate + " - " + spec.Title,
	}
}

func EncodePNGWithText(img image.Image, metadata map[string]string) ([]byte, error) {
	var base bytes.Buffer
	if err := png.Encode(&base, img); err != nil {
		return nil, err
	}
	encoded := base.Bytes()
	if len(encoded) < 33 || string(encoded[12:16]) != "IHDR" {
		return nil, fmt.Errorf("unexpected PNG header")
	}

	keys := make([]string, 0, len(metadata))
	for key := range metadata {
		if strings.ContainsAny(key, "\x00\n\r") {
			return nil, fmt.Errorf("invalid PNG text keyword %q", key)
		}
		keys = append(keys, key)
	}
	sort.Strings(keys)

	var chunks bytes.Buffer
	for _, key := range keys {
		payload := append([]byte(key), 0)
		payload = append(payload, []byte(strings.ReplaceAll(metadata[key], "\n", " "))...)
		if err := writePNGChunk(&chunks, "tEXt", payload); err != nil {
			return nil, err
		}
	}

	result := make([]byte, 0, len(encoded)+chunks.Len())
	result = append(result, encoded[:33]...)
	result = append(result, chunks.Bytes()...)
	result = append(result, encoded[33:]...)
	return result, nil
}

func writePNGChunk(w *bytes.Buffer, kind string, payload []byte) error {
	if len(kind) != 4 || len(payload) > int(^uint32(0)) {
		return fmt.Errorf("invalid PNG chunk")
	}
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(payload)))
	w.Write(length[:])
	w.WriteString(kind)
	w.Write(payload)

	checksum := crc32.NewIEEE()
	checksum.Write([]byte(kind))
	checksum.Write(payload)
	var crc [4]byte
	binary.BigEndian.PutUint32(crc[:], checksum.Sum32())
	w.Write(crc[:])
	return nil
}
