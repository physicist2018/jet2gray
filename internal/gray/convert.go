// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

// Package gray переводит рисунки в оттенки серого, по возможности
// восстанавливая значения, закодированные радужной палитрой.
package gray

import (
	"image"
	"image/color"

	"github.com/physicist2018/jet2gray/internal/contrast"
	"github.com/physicist2018/jet2gray/internal/palette"
)

// Options управляет переводом изображения в оттенки серого.
type Options struct {
	// UndoPalette разворачивать палитру обратно в значения, а не просто
	// переводить цвет в яркость.
	UndoPalette bool
	// Contrast — коррекция контраста, применяется только к областям
	// палитры (данным), не затрагивая подписи и фон.
	Contrast contrast.Correction
}

// Convert переводит изображение в 8-битный grayscale.
func Convert(img image.Image, opts Options) *image.Gray {
	b := img.Bounds()
	w := b.Dx()
	out := image.NewGray(b)

	match := luminance
	var mask []bool
	if opts.UndoPalette && !isGrayscale(img) {
		// области палитры меньше ~0.05% площади считаем шумом
		minArea := w * b.Dy() / 2000
		if minArea < 100 {
			minArea = 100
		}
		mask = palette.ColormapMask(img, minArea)
		if palette.LooksLikeJet(img, mask) {
			match = newMatcher(palette.Nearest)
		} else {
			// палитра не jet: переводим по оттенку, чтобы не было
			// ложных границ между тёмным и светлым
			match = newMatcher(palette.HueValue)
		}
	}

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl := pixel8(img.At(x, y).RGBA())

			var v uint8
			switch {
			case r == 255 && g == 255 && bl == 255:
				// абсолютно белый оставляем без изменений
				v = 255
			case r == 0 && g == 0 && bl == 0:
				// абсолютно чёрный оставляем без изменений
				v = 0
			case mask != nil && !mask[(y-b.Min.Y)*w+(x-b.Min.X)]:
				// не палитра: подписи, рамка, сглаживание — обычная яркость
				v = luminance(r, g, bl)
			default:
				v = match(r, g, bl)
			}
			out.SetGray(x, y, color.Gray{Y: v})
		}
	}

	correctContrast(out, mask, opts.Contrast)
	return out
}

// correctContrast растягивает уровни и/или применяет гамму отдельным
// проходом. Корректируются только области палитры (данные): подписи,
// рамка и фон остаются как были, чтобы текст не «вспыхивал» ореолами.
func correctContrast(out *image.Gray, mask []bool, c contrast.Correction) {
	if !c.Active() {
		return
	}
	all := mask == nil
	w := out.Bounds().Dx()

	var hist [256]int
	total := 0
	forEachPixel(out, w, func(i int, v uint8) {
		if all || mask[i] {
			hist[v]++
			total++
		}
	})
	if total == 0 {
		return
	}

	lut := c.LUT(&hist, total)
	forEachPixel(out, w, func(i int, v uint8) {
		if !all && !mask[i] {
			return
		}
		out.Pix[(i/w)*out.Stride+i%w] = lut[v]
	})
}

// forEachPixel обходит пиксели серого изображения в порядке слева
// направо, сверху вниз, передавая линейный индекс и значение.
func forEachPixel(img *image.Gray, w int, fn func(i int, v uint8)) {
	i := 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		row := img.Pix[y*img.Stride : y*img.Stride+w]
		for _, v := range row {
			fn(i, v)
			i++
		}
	}
}

// isGrayscale сообщает, все ли пиксели изображения серые (R == G == B).
func isGrayscale(img image.Image) bool {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			if r != g || g != bl {
				return false
			}
		}
	}
	return true
}

// pixel8 возвращает цвет пикселя, наложенного на белый фон
// (полупрозрачность учитывается), в 8 битах на канал.
func pixel8(r16, g16, b16, a16 uint32) (r, g, b uint8) {
	a := float64(a16) / 65535
	blend := func(c uint32) uint8 {
		return uint8(float64(c>>8)*a + 255*(1-a) + 0.5)
	}
	return blend(r16), blend(g16), blend(b16)
}

// luminance — обычная яркостная свёртка: Y = 0.299R + 0.587G + 0.114B.
func luminance(r, g, b uint8) uint8 {
	y := 0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)
	return uint8(y + 0.5)
}

// newMatcher кеширует результат перевода цвета (5 бит на канал) — это
// в разы быстрее, чем считать на каждый пиксель.
func newMatcher(f func(r, g, b uint8) uint8) func(r, g, b uint8) uint8 {
	cache := make([]int16, 32*32*32)
	for i := range cache {
		cache[i] = -1
	}
	return func(r, g, b uint8) uint8 {
		idx := (int(r)>>3)<<10 | (int(g)>>3)<<5 | int(b)>>3
		if v := cache[idx]; v >= 0 {
			return uint8(v)
		}
		v := int16(f(r, g, b))
		cache[idx] = v
		return uint8(v)
	}
}
