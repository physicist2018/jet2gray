// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

package gray

import (
	"image"
	"image/color"
	"testing"

	"github.com/physicist2018/jet2gray/internal/contrast"
	"github.com/physicist2018/jet2gray/internal/imageio"
)

// splitImage строит изображение из двух цветных половин.
func splitImage(left, right color.RGBA) *image.RGBA {
	const w, h = 100, 100
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := left
			if x >= w/2 {
				c = right
			}
			img.Set(x, y, c)
		}
	}
	return img
}

func TestConvertUndoesJet(t *testing.T) {
	img := splitImage(
		color.RGBA{R: 255, A: 255}, // красный — верх jet
		color.RGBA{B: 255, A: 255}, // синий — низ jet
	)
	out := Convert(img, Options{UndoPalette: true})

	red, blue := out.GrayAt(10, 50).Y, out.GrayAt(90, 50).Y
	// в matplotlib jet чистый красный — не край палитры (край — тёмно-красный),
	// а чистый синий — начало палитры
	if red < 200 || red > 240 {
		t.Errorf("красный развернулся в %d, хотим ~223", red)
	}
	if blue > 40 {
		t.Errorf("синий развернулся в %d, хотим ~0", blue)
	}
}

func TestConvertDirectUsesLuminance(t *testing.T) {
	img := splitImage(color.RGBA{R: 255, A: 255}, color.RGBA{B: 255, A: 255})
	out := Convert(img, Options{UndoPalette: false})

	if got, want := out.GrayAt(10, 50).Y, luminance(255, 0, 0); got != want {
		t.Errorf("без разворота красный = %d, хотим %d", got, want)
	}
	if got, want := out.GrayAt(90, 50).Y, luminance(0, 0, 255); got != want {
		t.Errorf("без разворота синий = %d, хотим %d", got, want)
	}
}

func TestConvertIgnoresSmallColorSpecks(t *testing.T) {
	const size = 100
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		for x := range size {
			img.Set(x, y, color.RGBA{R: 255, G: 255, B: 255, A: 255})
		}
	}
	// белый фон и одна мелкая цветная крапинка (меньше minArea)
	for y := 10; y < 14; y++ {
		for x := 10; x < 14; x++ {
			img.Set(x, y, color.RGBA{B: 255, A: 255})
		}
	}
	// крупная цветная область — уже данные
	for y := 40; y < 90; y++ {
		for x := 40; x < 90; x++ {
			img.Set(x, y, color.RGBA{B: 255, A: 255})
		}
	}

	out := Convert(img, Options{UndoPalette: true})
	if got, want := out.GrayAt(11, 11).Y, luminance(0, 0, 255); got != want {
		t.Errorf("крапинка переведена как %d, хотим яркость %d", got, want)
	}
	if got := out.GrayAt(60, 60).Y; got > 40 {
		t.Errorf("крупная область палитры переведена как %d, хотим ~0", got)
	}
	if got := out.GrayAt(95, 5).Y; got != 255 {
		t.Errorf("белый фон стал %d, хотим 255", got)
	}
}

func TestConvertKeepsGrayscale(t *testing.T) {
	const size = 10
	img := image.NewGray(image.Rect(0, 0, size, size))
	for i := range img.Pix {
		img.Pix[i] = uint8(i * 2)
	}

	out := Convert(img, Options{UndoPalette: true, Contrast: contrast.Correction{Gamma: 1}})
	for i := range img.Pix {
		if out.Pix[i] != img.Pix[i] {
			t.Fatalf("пиксель %d изменился: %d -> %d", i, img.Pix[i], out.Pix[i])
		}
	}
}

func TestConvertSampleImage(t *testing.T) {
	const path = "../../testdata/sample.tiff"
	img, err := imageio.Load(path)
	if err != nil {
		t.Skipf("нет образца %s: %v", path, err)
	}

	out := Convert(img, Options{UndoPalette: true})
	if got, want := out.Bounds().Size(), img.Bounds().Size(); got != want {
		t.Fatalf("размер результата %v, хотим %v", got, want)
	}
	// результат должен быть настоящим grayscale с ненулевым разбросом
	min, max := 255, 0
	for _, v := range out.Pix {
		if int(v) < min {
			min = int(v)
		}
		if int(v) > max {
			max = int(v)
		}
	}
	if max-min < 32 {
		t.Errorf("контраст результата слишком низкий: %d..%d", min, max)
	}
}

func TestNewMatcherCaches(t *testing.T) {
	calls := 0
	m := newMatcher(func(r, g, b uint8) uint8 {
		calls++
		return r
	})
	for range 10 {
		if got := m(100, 100, 100); got != 100 {
			t.Fatalf("matcher вернул %d, хотим 100", got)
		}
	}
	if calls != 1 {
		t.Errorf("функция вызвана %d раз, хотим 1 (кеш)", calls)
	}
}
