// jet2gray — перевод рисунков с радужной палитрой (colormap) в оттенки серого.
// Copyright (C) 2026 Шмирко Константин <kshmirko@dvo.ru>
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, version 3 of the License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.
//
// SPDX-License-Identifier: GPL-3.0-only

// Command jet2gray переводит рисунок с радужной палитрой (colormap)
// в оттенки серого, по возможности восстанавливая исходные значения.
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/physicist2018/jet2gray/internal/contrast"
	"github.com/physicist2018/jet2gray/internal/gray"
	"github.com/physicist2018/jet2gray/internal/imageio"
)

// version подставляется при сборке релиза:
//
//	go build -ldflags "-X main.version=v0.0.1" ./cmd/jet2gray
var version = "dev"

func main() {
	var (
		direct  = flag.Bool("direct", false, "не разворачивать jet, просто перевести в оттенки серого")
		gamma   = flag.Float64("gamma", 1, "контраст данных: гамма; <1 светлее тёмные тона (детализация синего), >1 темнее")
		levels  = flag.String("levels", "", "растянуть уровни данных: LO,HI (например 0,64 — расширить синий диапазон)")
		auto    = flag.Bool("auto", false, "авто-контраст данных: окно растяжки уровней по гистограмме (с отсечкой 0.5% по краям)")
		showVer = flag.Bool("version", false, "показать версию и выйти")
	)

	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(), "использование: %s [флаги] input.(tif|tiff|jpg|jpeg|png) output.(png|tif|tiff|jpg|jpeg)\n\n", os.Args[0])
		flag.PrintDefaults()
	}
	flag.Parse()

	if *showVer {
		fmt.Println(version)
		return
	}
	if flag.NArg() != 2 {
		flag.Usage()
		os.Exit(2)
	}
	if *gamma <= 0 {
		log.Fatalf("gamma должна быть больше 0, получено %v", *gamma)
	}

	corr, err := parseCorrection(*gamma, *levels, *auto)
	if err != nil {
		log.Fatal(err)
	}

	in, out := flag.Arg(0), flag.Arg(1)
	if !imageio.InputSupported(in) {
		log.Fatalf("неподдерживаемый входной формат: %s", in)
	}

	img, err := imageio.Load(in)
	if err != nil {
		log.Fatalf("не удалось открыть %s: %v", in, err)
	}

	result := gray.Convert(img, gray.Options{
		UndoPalette: !*direct,
		Contrast:    corr,
	})

	if err := imageio.Save(out, result); err != nil {
		log.Fatalf("не удалось сохранить %s: %v", out, err)
	}

	b := result.Bounds()
	fmt.Printf("готово: %s -> %s (%dx%d)\n", in, out, b.Dx(), b.Dy())
}

// parseCorrection собирает коррекцию контраста из флагов [-levels | -auto].
func parseCorrection(gamma float64, levels string, auto bool) (contrast.Correction, error) {
	c := contrast.Correction{Gamma: gamma}
	switch {
	case auto && levels != "":
		return c, fmt.Errorf("-auto и -levels нельзя задавать одновременно")
	case auto:
		c.Stretch, c.Auto = true, true
	case levels != "":
		lo, hi, err := contrast.ParseLevels(levels)
		if err != nil {
			return c, fmt.Errorf("неверные уровни %q: %w", levels, err)
		}
		c.Stretch, c.Lo, c.Hi = true, lo, hi
	}
	return c, nil
}
