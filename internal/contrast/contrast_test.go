// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

package contrast

import "testing"

func TestParseLevels(t *testing.T) {
	tests := []struct {
		in      string
		lo, hi  int
		wantErr bool
	}{
		{in: "0,64", lo: 0, hi: 64},
		{in: " 10,200 ", lo: 10, hi: 200},
		{in: "", wantErr: true},
		{in: "10", wantErr: true},
		{in: "64,0", wantErr: true},
		{in: "-1,10", wantErr: true},
		{in: "0,256", wantErr: true},
	}
	for _, tt := range tests {
		lo, hi, err := ParseLevels(tt.in)
		if tt.wantErr {
			if err == nil {
				t.Errorf("ParseLevels(%q): ожидали ошибку, получили %d,%d", tt.in, lo, hi)
			}
			continue
		}
		if err != nil {
			t.Errorf("ParseLevels(%q): неожиданная ошибка: %v", tt.in, err)
			continue
		}
		if lo != tt.lo || hi != tt.hi {
			t.Errorf("ParseLevels(%q) = %d,%d, хотим %d,%d", tt.in, lo, hi, tt.lo, tt.hi)
		}
	}
}

func TestZeroCorrectionIsNoOp(t *testing.T) {
	var zero Correction
	if zero.Active() {
		t.Fatal("нулевая коррекция не должна быть активной")
	}
}

func TestLUTIdentity(t *testing.T) {
	var hist [256]int
	for _, c := range []Correction{
		{},
		{Gamma: 1},
		{Gamma: 1, Stretch: true, Lo: 0, Hi: 255},
	} {
		lut := c.LUT(&hist, 0)
		for i := range lut {
			if int(lut[i]) != i {
				t.Fatalf("коррекция %+v: lut[%d] = %d, хотим %d", c, i, lut[i], i)
			}
		}
	}
}

func TestLUTStretchExpandsRange(t *testing.T) {
	c := Correction{Gamma: 1, Stretch: true, Lo: 0, Hi: 64}
	var hist [256]int
	lut := c.LUT(&hist, 0)

	if lut[0] != 0 {
		t.Errorf("lut[0] = %d, хотим 0", lut[0])
	}
	if lut[64] < 200 {
		t.Errorf("lut[64] = %d, окно должно растягиваться почти до 255", lut[64])
	}
	for i := 1; i < 256; i++ {
		if lut[i] < lut[i-1] {
			t.Fatalf("lut немонотонна: lut[%d] = %d < lut[%d] = %d", i, lut[i], i-1, lut[i-1])
		}
	}
}

func TestLUTAutoLevelsIgnoresOutliers(t *testing.T) {
	var hist [256]int
	for i := 10; i < 200; i++ {
		hist[i] = 100
	}
	hist[0] = 1 // единичный выброс не должен влиять на окно
	hist[255] = 1

	c := Correction{Gamma: 1, Stretch: true, Auto: true}
	lut := c.LUT(&hist, 19001)

	if lut[10] > 30 {
		t.Errorf("lut[10] = %d, нижняя граница окна должна быть у 10", lut[10])
	}
	if lut[255] < 240 {
		t.Errorf("lut[255] = %d, верхние уровни должны остаться светлыми", lut[255])
	}
}
