//go:build windows

package main

import (
	"bytes"
	"image/png"
	"testing"
)

func TestRenderDynamicIconUsesPhoenixMark(t *testing.T) {
	if loadPhoenixGlyphMask() == nil {
		t.Fatal("embedded phoenix glyph mask failed to load")
	}
	for _, theme := range []string{"obsidian", "light", "midnight"} {
		for _, size := range []int{16, 32, 64} {
			data := renderDynamicIconPNG(size, theme, "#638cff")
			if len(data) == 0 {
				t.Fatalf("renderDynamicIconPNG(%d, %s) returned empty", size, theme)
			}
			img, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("decode icon (%d, %s): %v", size, theme, err)
			}
			if img.Bounds().Dx() != size || img.Bounds().Dy() != size {
				t.Fatalf("icon bounds = %v, want %dx%d", img.Bounds(), size, size)
			}
		}
	}
	ico := buildDynamicICO("obsidian", "#638cff")
	if len(ico) == 0 {
		t.Fatal("buildDynamicICO returned empty")
	}
	if frame := extractICOFrame(ico, 32); len(frame) == 0 {
		t.Fatal("generated ICO has no 32px frame")
	}
}
