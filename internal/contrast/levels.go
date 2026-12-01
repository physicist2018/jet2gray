// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
// SPDX-License-Identifier: GPL-3.0-only

package contrast

import (
	"fmt"
	"strings"
)

// ParseLevels разбирает окно уровней вида "LO,HI".
func ParseLevels(s string) (lo, hi int, err error) {
	if _, err := fmt.Sscanf(strings.TrimSpace(s), "%d,%d", &lo, &hi); err != nil {
		return 0, 0, fmt.Errorf("ожидается LO,HI")
	}
	if lo < 0 || hi > 255 || lo >= hi {
		return 0, 0, fmt.Errorf("нужно 0 <= LO < HI <= 255")
	}
	return lo, hi, nil
}
