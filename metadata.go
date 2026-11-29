package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type ClipMetadata struct {
	SchemaVersion      int    `json:"schemaVersion"`
	Project            string `json:"project"`
	ClipID             string `json:"clipId"`
	SourceFile         string `json:"sourceFile"`
	Scene              string `json:"scene"`
	Shot               string `json:"shot"`
	Take               int    `json:"take"`
	Camera             string `json:"camera"`
	Director           string `json:"director"`
	Date               string `json:"date"`
	Location           string `json:"location"`
	Lens               string `json:"lens"`
	FPSNumerator       int    `json:"fpsNumerator"`
	FPSDenominator     int    `json:"fpsDenominator"`
	DropFrame          bool   `json:"dropFrame"`
	StartTimecode      string `json:"startTimecode"`
	StartAbsoluteFrame int    `json:"startAbsoluteFrame"`
	DurationFrames     int    `json:"durationFrames"`
}

func LoadClip(path string) (ClipMetadata, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return ClipMetadata{}, fmt.Errorf("read metadata: %w", err)
	}
	var clip ClipMetadata
	if err := json.Unmarshal(data, &clip); err != nil {
		return ClipMetadata{}, fmt.Errorf("decode metadata: %w", err)
	}
	if err := clip.Validate(); err != nil {
		return ClipMetadata{}, fmt.Errorf("metadata %s: %w", path, err)
	}
	return clip, nil
}

func (clip ClipMetadata) Validate() error {
	required := map[string]string{
		"project": clip.Project, "clipId": clip.ClipID, "sourceFile": clip.SourceFile,
		"scene": clip.Scene, "shot": clip.Shot, "camera": clip.Camera,
		"director": clip.Director, "date": clip.Date, "location": clip.Location,
		"lens": clip.Lens, "startTimecode": clip.StartTimecode,
	}
	for field, value := range required {
		if strings.TrimSpace(value) == "" {
			return fmt.Errorf("%s is required", field)
		}
	}
	if clip.SchemaVersion != 1 {
		return fmt.Errorf("unsupported schemaVersion %d", clip.SchemaVersion)
	}
	if clip.Take < 1 || clip.Take > 99 {
		return fmt.Errorf("take must be between 1 and 99")
	}
	if clip.FPSNumerator <= 0 || clip.FPSDenominator <= 0 {
		return fmt.Errorf("fps must be positive")
	}
	if clip.DurationFrames <= 0 {
		return fmt.Errorf("durationFrames must be positive")
	}
	if nominal := nominalFPS(clip.FPSNumerator, clip.FPSDenominator); clip.DropFrame && nominal != 30 && nominal != 60 {
		return fmt.Errorf("drop-frame is only supported for 29.97 or 59.94 fps")
	}
	startFrame, err := ParseTimecode(clip.StartTimecode, clip.FPSNumerator, clip.FPSDenominator, clip.DropFrame)
	if err != nil {
		return err
	}
	if startFrame != clip.StartAbsoluteFrame {
		return fmt.Errorf("startAbsoluteFrame is %d but %s resolves to %d",
			clip.StartAbsoluteFrame, clip.StartTimecode, startFrame)
	}
	if clip.StartAbsoluteFrame+clip.DurationFrames > framesPerDayBase*nominalFPS(clip.FPSNumerator, clip.FPSDenominator) {
		return fmt.Errorf("clip crosses a 24-hour timecode boundary")
	}
	return nil
}

func (clip ClipMetadata) FPSLabel() string {
	return formatRate(clip.FPSNumerator, clip.FPSDenominator)
}

func (clip ClipMetadata) RateLabel() string {
	if clip.DropFrame {
		return clip.FPSLabel() + " DF"
	}
	return clip.FPSLabel() + " NDF"
}

func (clip ClipMetadata) TimecodeAt(offset int) (string, error) {
	if offset < 0 {
		return "", fmt.Errorf("frame offset cannot be negative")
	}
	return FormatTimecode(clip.StartAbsoluteFrame+offset, clip.FPSNumerator, clip.FPSDenominator, clip.DropFrame)
}

func (clip ClipMetadata) AbsoluteFrame(offset int) int {
	return clip.StartAbsoluteFrame + offset
}

func (clip ClipMetadata) DurationTimecode() string {
	return MustFormatTimecode(clip.DurationFrames, clip.FPSNumerator, clip.FPSDenominator, clip.DropFrame)
}

func (clip ClipMetadata) SlateLabel() string {
	return fmt.Sprintf("SCENE %s / SHOT %s / TAKE %d", clip.Scene, clip.Shot, clip.Take)
}
