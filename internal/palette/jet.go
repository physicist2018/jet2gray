// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

package palette

import "math"

// jet — таблица из 256 цветов палитры jet: та же формула, что
// в matplotlib (v -> RGB).
var jet = buildJet()

func buildJet() [256][3]uint8 {
	var lut [256][3]uint8
	for i := range lut {
		v := float64(i) / 255
		lut[i][0] = to8(clamp01(1.5 - math.Abs(4*v-3))) // R
		lut[i][1] = to8(clamp01(1.5 - math.Abs(4*v-2))) // G
		lut[i][2] = to8(clamp01(1.5 - math.Abs(4*v-1))) // B
	}
	return lut
}

func clamp01(x float64) float64 {
	if x < 0 {
		return 0
	}
	if x > 1 {
		return 1
	}
	return x
}

func to8(x float64) uint8 { return uint8(x*255 + 0.5) }

// NearestColor ищет ближайший цвет палитры jet: возвращает индекс
// и квадрат расстояния до него.
func NearestColor(r, g, b uint8) (index uint8, distSq int) {
	best, bestD := 0, 1<<30
	for i := range jet {
		dr := int(r) - int(jet[i][0])
		dg := int(g) - int(jet[i][1])
		db := int(b) - int(jet[i][2])
		if d := dr*dr + dg*dg + db*db; d < bestD {
			bestD, best = d, i
		}
	}
	return uint8(best), bestD
}

// Nearest переводит цвет в индекс палитры jet (0..255).
func Nearest(r, g, b uint8) uint8 {
	i, _ := NearestColor(r, g, b)
	return i
}
