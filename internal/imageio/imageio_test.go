// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

package imageio

import (
	"image"
	"image/color"
	"path/filepath"
	"testing"
)

func testImage() *image.Gray {
	img := image.NewGray(image.Rect(0, 0, 4, 4))
	for i := range img.Pix {
		img.Pix[i] = uint8(i * 16)
	}
	return img
}

func TestSaveLoadRoundTrip(t *testing.T) {
	for _, ext := range []string{".png", ".tiff", ".jpg"} {
		t.Run(ext, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "out"+ext)
			if err := Save(path, testImage()); err != nil {
				t.Fatalf("Save: %v", err)
			}
			img, err := Load(path)
			if err != nil {
				t.Fatalf("Load: %v", err)
			}
			if got, want := img.Bounds().Size(), image.Pt(4, 4); got != want {
				t.Fatalf("размер %v, хотим %v", got, want)
			}
		})
	}
}

func TestSaveDefaultsToPNG(t *testing.T) {
	path := filepath.Join(t.TempDir(), "out.bin")
	if err := Save(path, testImage()); err != nil {
		t.Fatalf("Save: %v", err)
	}
	// PNG-сигнатура: \x89PNG
	img, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if img.At(0, 0) != (color.Gray{Y: 0}) {
		t.Errorf("пиксель (0,0) = %v, хотим чёрный", img.At(0, 0))
	}
}

func TestInputSupported(t *testing.T) {
	tests := map[string]bool{
		"a.tif":  true,
		"a.TIFF": true,
		"a.jpg":  true,
		"a.jpeg": true,
		"a.png":  true,
		"a.PNG":  true,
		"a.bmp":  false,
		"noext":  false,
	}
	for path, want := range tests {
		if got := InputSupported(path); got != want {
			t.Errorf("InputSupported(%q) = %v, хотим %v", path, got, want)
		}
	}
}
