.PHONY: build

build:
	@if [ -z "$(version)" ]; then \
		echo "Error: version variable is not set. Please set it using 'make build version=<version>'"; \
		exit 1; \
	fi

	@go build -o bin/hyprset -ldflags="-X 'github.com/martinpetrdev/hyprset/internal/buildinfo.version=$(version)'" ./main.go
