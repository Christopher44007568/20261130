package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"image/png"
	"os"
	"strings"
	"testing"
)

func TestRenderSetMatchesClipMetadata(t *testing.T) {
	clip, err := LoadClip("metadata/A014_C003.json")
	if err != nil {
		t.Fatal(err)
	}
	manifest, err := RenderSet(clip, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if len(manifest.Renders) != 3 {
		t.Fatalf("renders = %d, want 3", len(manifest.Renders))
	}

	want := map[string]struct {
		frame int
		tc    string
	}{
		"slate_start": {0, "01:00:00;00"},
		"shooting":    {360, "01:00:12;00"},
		"playback":    {540, "01:00:18;00"},
	}
	for _, render := range manifest.Renders {
		expected := want[render.State]
		if render.FrameNumber != expected.frame || render.Timecode != expected.tc {
			t.Errorf("%s has frame/timecode %d/%s, want %d/%s",
				render.State, render.FrameNumber, render.Timecode, expected.frame, expected.tc)
		}
		if render.Scene != clip.Scene || render.Shot != clip.Shot || render.Take != clip.Take {
			t.Errorf("%s slate metadata drifted: scene=%s shot=%s take=%d",
				render.State, render.Scene, render.Shot, render.Take)
		}
		if !strings.Contains(render.Timecode, ";") {
			t.Errorf("%s drop-frame timecode %q lacks semicolon", render.State, render.Timecode)
		}
		data, err := os.ReadFile(render.File)
		if err != nil {
			t.Fatal(err)
		}
		if len(data) != render.Bytes {
			t.Errorf("%s bytes = %d, manifest says %d", render.State, len(data), render.Bytes)
		}
		digest := sha256.Sum256(data)
		if hex.EncodeToString(digest[:]) != render.SHA256 {
			t.Errorf("%s sha256 does not match manifest", render.State)
		}
		text := readPNGText(t, data)
		assertText(t, render.State, text, "FrameNumber", itoa(expected.frame))
		assertText(t, render.State, text, "Timecode", expected.tc)
		assertText(t, render.State, text, "Scene", clip.Scene)
		assertText(t, render.State, text, "Shot", clip.Shot)
		assertText(t, render.State, text, "Take", itoa(clip.Take))
		assertText(t, render.State, text, "DropFrame", "true")
		assertText(t, render.State, text, "Rate", "29.97 DF")
		if _, err := png.Decode(bytes.NewReader(data)); err != nil {
			t.Errorf("%s is not a valid PNG: %v", render.State, err)
		}
	}
}

func TestPlaybackUsesCurrentClipShot(t *testing.T) {
	clip, err := LoadClip("metadata/A014_C003.json")
	if err != nil {
		t.Fatal(err)
	}
	clip.Scene = "22"
	clip.Shot = "9Z"
	clip.Take = 7

	manifest, err := RenderSet(clip, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, render := range manifest.Renders {
		if render.State != "playback" {
			continue
		}
		if render.Scene != "22" || render.Shot != "9Z" || render.Take != 7 {
			t.Fatalf("playback record has stale slate: %s %s %d", render.Scene, render.Shot, render.Take)
		}
		assertText(t, "playback", render.EmbeddedMetadata, "Slate", "SCENE 22 / SHOT 9Z / TAKE 7")
		assertText(t, "playback", render.EmbeddedMetadata, "Shot", "9Z")
	}
}

func assertText(t *testing.T, state string, values map[string]string, key, want string) {
	t.Helper()
	if got := values[key]; got != want {
		t.Errorf("%s %s = %q, want %q", state, key, got, want)
	}
}

func readPNGText(t *testing.T, data []byte) map[string]string {
	t.Helper()
	values := make(map[string]string)
	if len(data) < 8 || !bytes.Equal(data[:8], []byte("\x89PNG\r\n\x1a\n")) {
		t.Fatal("invalid PNG signature")
	}
	for offset := 8; offset+12 <= len(data); {
		length := int(binary.BigEndian.Uint32(data[offset : offset+4]))
		kind := string(data[offset+4 : offset+8])
		if offset+12+length > len(data) {
			t.Fatal("truncated PNG chunk")
		}
		payload := data[offset+8 : offset+8+length]
		if kind == "tEXt" {
			parts := bytes.SplitN(payload, []byte{0}, 2)
			if len(parts) == 2 {
				values[string(parts[0])] = string(parts[1])
			}
		}
		checksum := crc32.ChecksumIEEE(data[offset+4 : offset+8+length])
		if got := binary.BigEndian.Uint32(data[offset+8+length : offset+12+length]); got != checksum {
			t.Fatalf("bad CRC for %s chunk", kind)
		}
		offset += 12 + length
		if kind == "IEND" {
			break
		}
	}
	return values
}
