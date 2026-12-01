// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

package palette

import (
	"image"
	"image/color"
	"testing"
)

func TestJetPaletteIsSelfNearest(t *testing.T) {
	for i := range jet {
		c := jet[i]
		idx, dist := NearestColor(c[0], c[1], c[2])
		if dist != 0 {
			t.Fatalf("jet[%d] = %v не найден сам в себе, dist=%d", i, c, dist)
		}
		if jet[idx] != c {
			t.Fatalf("jet[%d] = %v развернулся в jet[%d] = %v", i, c, idx, jet[idx])
		}
	}
}

func TestJetEndpoints(t *testing.T) {
	// matplotlib jet: синий — минимум, красный — максимум.
	if got := Nearest(0, 0, 128); got != 0 {
		t.Errorf("Nearest(0,0,128) = %d, хотим 0", got)
	}
	if got := Nearest(128, 0, 0); got != 255 {
		t.Errorf("Nearest(128,0,0) = %d, хотим 255", got)
	}
}

func TestHueValue(t *testing.T) {
	tests := []struct {
		name    string
		r, g, b uint8
		want    uint8
	}{
		{"красный светлый", 255, 0, 0, 255},
		{"синий тёмный", 0, 0, 255, 0},
		{"зелёный посередине", 0, 255, 0, 128},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := HueValue(tt.r, tt.g, tt.b); got != tt.want {
				t.Errorf("HueValue(%d,%d,%d) = %d, хотим %d", tt.r, tt.g, tt.b, got, tt.want)
			}
		})
	}
}

func TestIsColormapColor(t *testing.T) {
	if !IsColormapColor(200, 0, 0) {
		t.Error("насыщенный красный должен считаться цветом палитры")
	}
	if IsColormapColor(200, 190, 180) {
		t.Error("пастельный цвет не должен считаться цветом палитры")
	}
}

func TestColormapMaskKeepsLargeAreas(t *testing.T) {
	const size = 20
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 5; y < 15; y++ {
		for x := 5; x < 15; x++ {
			img.Set(x, y, color.RGBA{R: 200, A: 255})
		}
	}

	mask := ColormapMask(img, 50)
	if got := count(mask); got != 100 {
		t.Fatalf("в маске %d пикселей, хотим 100", got)
	}
	if mask[0] || !mask[10*size+10] {
		t.Error("маска должна покрывать крупный блок и не покрывать фон")
	}
}

func TestLooksLikeJet(t *testing.T) {
	w, h := 256, 4
	jetImg := image.NewRGBA(image.Rect(0, 0, w, h))
	magenta := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		for y := 0; y < h; y++ {
			c := jet[x]
			jetImg.Set(x, y, color.RGBA{R: c[0], G: c[1], B: c[2], A: 255})
			magenta.Set(x, y, color.RGBA{R: 255, G: 0, B: 255, A: 255})
		}
	}

	if !LooksLikeJet(jetImg, allTrue(w*h)) {
		t.Error("градиент jet должен распознаваться как jet")
	}
	if LooksLikeJet(magenta, allTrue(w*h)) {
		t.Error("пурпурная палитра не должна распознаваться как jet")
	}
}

func count(mask []bool) int {
	n := 0
	for _, ok := range mask {
		if ok {
			n++
		}
	}
	return n
}

func allTrue(n int) []bool {
	mask := make([]bool, n)
	for i := range mask {
		mask[i] = true
	}
	return mask
}
