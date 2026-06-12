.PHONY: help deps test test-cover run build clean

help:
	@echo "Comandos disponibles:"
	@echo "  make deps       - Descarga dependencias"
	@echo "  make test       - Ejecuta pruebas unitarias e integración"
	@echo "  make test-cover - Ejecuta pruebas con cobertura"
	@echo "  make run        - Inicia el servidor en :8000"
	@echo "  make build      - Compila el binario"
	@echo "  make clean      - Limpia artefactos"

deps:
	go mod download
	go mod tidy

test:
	go test ./... -race -count=1

test-cover:
	go test ./... -race -count=1 -coverprofile=coverage.out
	go tool cover -func=coverage.out

run:
	go run ./cmd/server

build:
	go build -o bin/mutants-go ./cmd/server

clean:
	rm -rf bin coverage.out
