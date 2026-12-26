.PHONY: build test vet lint vulncheck fmt-check licenses licenses-check check examples

build:
	mkdir -p bin
	go build -trimpath -o bin/beaconcast ./cmd/beaconcast

test:
	go test ./...

vet:
	go vet ./...

# golangci-lint's default linters: errcheck, govet, ineffassign, staticcheck,
# and unused.
lint:
	golangci-lint run ./...
	actionlint

# Needs network access to the Go vulnerability database.
vulncheck:
	govulncheck ./...

fmt-check:
	@test -z "$$(gofmt -l .)" || { gofmt -l .; exit 1; }

# Copy the license texts of linked dependencies into licenses/.
licenses:
	rm -rf licenses
	sh scripts/licenses.sh

licenses-check:
	sh scripts/licenses.sh --check

check: fmt-check vet lint licenses-check test build

# Regenerate the example renders in examples/.
examples: build
	set -e; for theme in beacon havoc-pro; do \
		for mode in dark light; do \
			base=examples/situational-awareness; \
			if [ "$$theme" != beacon ]; then base=$$base-$$theme; fi; \
			bin/beaconcast render --theme $$theme --mode $$mode \
				--svg $$base-$$mode.svg --gif $$base-$$mode.gif \
				examples/situational-awareness.toml; \
		done; \
	done
