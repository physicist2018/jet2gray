// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

// Package contrast описывает коррекцию контраста результата:
// растяжку уровней с мягкими плечами и гамма-коррекцию.
package contrast

import "math"

// Плечо уровней: насколько «съедается» у края диапазона и его крутизна.
const (
	shoulder     = 24.0
	shoulderKnee = 32.0
)

// Correction описывает коррекцию контраста результата.
// Нулевое значение ничего не меняет.
type Correction struct {
	Gamma   float64 // гамма (0 или 1 — без изменений)
	Stretch bool    // растягивать уровни
	Auto    bool    // окно растяжки считать по гистограмме
	Lo, Hi  int     // окно растяжки, если Auto == false
}

// Active сообщает, меняет ли коррекция изображение.
func (c Correction) Active() bool {
	return c.Stretch || c.gamma() != 1
}

// gamma возвращает эффективную гамму: 0 (нулевое значение поля)
// означает отсутствие коррекции.
func (c Correction) gamma() float64 {
	if c.Gamma <= 0 {
		return 1
	}
	return c.Gamma
}

// LUT строит таблицу коррекции уровней серого по гистограмме hist
// (total — общее число учтённых пикселей): растяжка окна с мягкими
// плечами, затем гамма. 0 и 255 остаются на месте.
func (c Correction) LUT(hist *[256]int, total int) [256]uint8 {
	lo, hi := c.Lo, c.Hi
	if c.Auto {
		lo, hi = autoLevels(hist, total)
	}
	var lut [256]uint8
	for i := range lut {
		x := float64(i)
		if c.Stretch {
			x = levelsMap(x, float64(lo), float64(hi))
		}
		if g := c.gamma(); g != 1 {
			x = 255 * math.Pow(x/255, g)
		}
		lut[i] = uint8(x + 0.5)
	}
	return lut
}

// autoLevels — окно растяжки по гистограмме: с каждого края
// отбрасывается по 0.5% пикселей, чтобы редкие выбросы не мешали.
func autoLevels(hist *[256]int, total int) (lo, hi int) {
	clip := total / 200
	lo, hi = 0, 255
	acc := 0
	for i := range hist {
		acc += hist[i]
		if acc > clip {
			lo = i
			break
		}
	}
	acc = 0
	for i := len(hist) - 1; i >= 0; i-- {
		acc += hist[i]
		if acc > clip {
			hi = i
			break
		}
	}
	if hi <= lo {
		return 0, 255
	}
	return lo, hi
}

// levelsMap растягивает окно [lo, hi] на 0..255 с мягкими плечами:
// значения внутри окна отображаются линейно, а перелёт за окно не
// отсекается в 0/255, а плавно к ним приближается. Если окно занимает
// весь диапазон, отображение тождественное.
func levelsMap(x, lo, hi float64) float64 {
	var bot, top float64
	if lo > 0 {
		bot = shoulder
	}
	if hi < 255 {
		top = shoulder
	}
	s := bot + (x-lo)*(255-bot-top)/(hi-lo)
	switch {
	case s < bot:
		u := bot - s
		return bot * shoulderKnee / (shoulderKnee + u)
	case s > 255-top:
		u := s - (255 - top)
		return 255 - top*shoulderKnee/(shoulderKnee+u)
	}
	return s
}
