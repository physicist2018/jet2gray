BINARY  := jet2gray
PKG     := ./cmd/jet2gray
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X main.version=$(VERSION)

PLATFORMS := linux/amd64 windows/amd64 darwin/arm64

.PHONY: all build test vet fmt fmt-check run sample clean dist

all: build

## build: собрать бинарник для текущей платформы в bin/
build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o bin/$(BINARY) $(PKG)

## test: запустить тесты
test:
	go test ./...

## vet: статический анализ
vet:
	go vet ./...

## fmt: отформатировать код
fmt:
	gofmt -w .

## fmt-check: проверить форматирование (для CI)
fmt-check:
	@files=$$(gofmt -l .); if [ -n "$$files" ]; then echo "не отформатировано:"; echo "$$files"; exit 1; fi

## run: пример запуска на образце из testdata
run: build
	./bin/$(BINARY) -auto testdata/sample.tiff out.png

## sample: перевести образец во все поддерживаемые форматы
sample: build
	./bin/$(BINARY) testdata/sample.tiff out.tiff
	./bin/$(BINARY) testdata/sample.tiff out.png

## dist: кросс-сборка для linux, windows и macOS (arm64) в dist/
dist:
	@mkdir -p dist
	@for platform in $(PLATFORMS); do \
		os=$${platform%/*}; arch=$${platform#*/}; ext=""; \
		if [ "$$os" = "windows" ]; then ext=".exe"; fi; \
		echo "-> $$os/$$arch"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath \
			-ldflags "$(LDFLAGS)" \
			-o "dist/$(BINARY)_$${os}_$${arch}$${ext}" $(PKG) || exit 1; \
	done

## clean: удалить артефакты сборки
clean:
	rm -rf bin dist out.png out.tiff
