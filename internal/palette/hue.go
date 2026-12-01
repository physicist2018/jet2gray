// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

package palette

// Hue возвращает оттенок цвета в градусах [0, 360).
func Hue(r, g, b uint8) float64 {
	R, G, B := float64(r), float64(g), float64(b)
	mx, mn := maxMin(r, g, b)
	if mx == mn {
		return 0
	}
	d := float64(mx) - float64(mn)
	var h float64
	switch mx {
	case r:
		h = 60 * ((G - B) / d)
	case g:
		h = 60 * (2 + (B-R)/d)
	default:
		h = 60 * (4 + (R-G)/d)
	}
	if h < 0 {
		h += 360
	}
	return h
}

// blueHue — оттенок «нижнего» края радужных палитр (синий), в градусах.
const blueHue = 240

// HueValue переводит цвет палитры в уровень серого по оттенку:
// красный (0°) — светлый, синий (240°) — тёмный. У радужных палитр
// оттенок меняется вместе со значением монотонно, поэтому переходы
// получаются плавными, без ложных резких границ.
func HueValue(r, g, b uint8) uint8 {
	v := (blueHue - Hue(r, g, b)) * 255 / blueHue
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}
