// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

package palette

import (
	"image"
	"math"
)

// jetLikeDistance — максимальное медианное расстояние до палитры jet,
// при котором считаем, что палитра рисунка действительно jet.
const jetLikeDistance = 30

// IsColormapColor распознаёт насыщенный цвет, характерный для палитры:
// большой разброс каналов. Серые и пастельные пиксели (подписи,
// сглаживание) под это условие не попадают.
func IsColormapColor(r, g, b uint8) bool {
	mx, mn := maxMin(r, g, b)
	return int(mx)-int(mn) >= 96
}

// ColormapMask помечает пиксели, лежащие в крупных сплошных областях
// цветной палитры (заливки, шкала цветов). Мелкие цветные крапинки
// (сглаживание и артефакты сжатия вокруг подписей и рамок) в маску
// не попадают: их потом переводим обычной яркостью, чтобы в тексте
// не появлялось светлых/белых вкраплений.
func ColormapMask(img image.Image, minArea int) []bool {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()

	sat := make([]bool, w*h)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl := pixel8(img.At(x, y).RGBA())
			sat[(y-b.Min.Y)*w+(x-b.Min.X)] = IsColormapColor(r, g, bl)
		}
	}

	keep := make([]bool, w*h)
	seen := make([]bool, w*h)
	stack := make([]int, 0, 1024)
	comp := make([]int, 0, 1024)

	for i := range sat {
		if !sat[i] || seen[i] {
			continue
		}
		comp = comp[:0]
		stack = append(stack[:0], i)
		seen[i] = true
		for len(stack) > 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			comp = append(comp, p)
			x, y := p%w, p/w
			if x > 0 && sat[p-1] && !seen[p-1] {
				seen[p-1] = true
				stack = append(stack, p-1)
			}
			if x < w-1 && sat[p+1] && !seen[p+1] {
				seen[p+1] = true
				stack = append(stack, p+1)
			}
			if y > 0 && sat[p-w] && !seen[p-w] {
				seen[p-w] = true
				stack = append(stack, p-w)
			}
			if y < h-1 && sat[p+w] && !seen[p+w] {
				seen[p+w] = true
				stack = append(stack, p+w)
			}
		}
		if len(comp) >= minArea {
			for _, p := range comp {
				keep[p] = true
			}
		}
	}
	return keep
}

// LooksLikeJet проверяет, близки ли цвета палитры рисунка к matplotlib
// jet. Если нет (например, радужные палитры вместо jet), разворот по
// индексу jet даёт ложные скачки на переходах между полосами.
//
// mask — маска областей палитры, полученная ColormapMask.
func LooksLikeJet(img image.Image, mask []bool) bool {
	type rgb struct{ r, g, b uint8 }
	counts := map[rgb]int{}
	b := img.Bounds()
	w := b.Dx()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if !mask[(y-b.Min.Y)*w+(x-b.Min.X)] {
				continue
			}
			r, g, bl := pixel8(img.At(x, y).RGBA())
			counts[rgb{r, g, bl}]++
		}
	}

	hist := make(map[int]int)
	total := 0
	for c, n := range counts {
		_, d2 := NearestColor(c.r, c.g, c.b)
		hist[int(math.Sqrt(float64(d2)))] += n
		total += n
	}
	if total == 0 {
		return true
	}
	acc := 0
	for d := 0; d < 443; d++ {
		acc += hist[d]
		if acc*2 >= total {
			return d <= jetLikeDistance
		}
	}
	return false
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
