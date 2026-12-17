#!/usr/bin/env sh
# Builds the Muchi Binary once the Format, Vet and Test Gates pass.
set -eu
cd -- "$(dirname -- "$0")"

BINARY="muchi-api"

verify_format() {
	bad=$(gofmt -l cmd internal | while IFS= read -r file; do
		if [ -n "$(tr -d '\r' < "$file" | gofmt -l)" ]; then
			printf '%s\n' "$file"
		fi
	done)
	if [ -n "$bad" ]; then
		printf '%s\n' "$bad"
		echo "❌ Format Check Failed"
		return 1
	fi
	echo "✅ Format Check Passed"
}

verify_vet() {
	if ! go vet ./...; then
		echo "❌ Vet Failed"
		return 1
	fi
	echo "✅ Vet Passed"
}

verify_tests() {
	if ! go test ./...; then
		echo "❌ Tests Failed"
		return 1
	fi
	echo "✅ Tests Passed"
}

build_binary() {
	CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o "$BINARY" ./cmd/muchi-api
	echo "✅ Binary Built at ./$BINARY"
}

verify_format
verify_vet
verify_tests
build_binary
