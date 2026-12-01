// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

// Package palette распознаёт радужные палитры (colormap) на рисунках
// и разворачивает цвет обратно в значение.
//
// Основной сценарий — палитра matplotlib jet: она монотонна по
// «свёрнутому» значению, поэтому цвет можно перевести в скаляр.
// Для прочих радужных палитр используется перевод по оттенку.
package palette

// maxMin возвращает максимальный и минимальный из каналов.
func maxMin(r, g, b uint8) (mx, mn uint8) {
	mx, mn = r, r
	if g > mx {
		mx = g
	}
	if b > mx {
		mx = b
	}
	if g < mn {
		mn = g
	}
	if b < mn {
		mn = b
	}
	return mx, mn
}
