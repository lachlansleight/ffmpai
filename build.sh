#!/usr/bin/env bash
# Cross-compile ffmpai for every supported platform into ./dist.
set -euo pipefail

cd "$(dirname "$0")"
out=dist
mkdir -p "$out"

# Supported targets: "GOOS GOARCH"
platforms=(
	"darwin arm64"  # macOS (Apple Silicon)
	"linux amd64"   # Linux (x86_64)
	"windows amd64" # Windows (x86_64)
)

for p in "${platforms[@]}"; do
	read -r os arch <<<"$p"
	name="ffmpai-${os}-${arch}"
	[ "$os" = "windows" ] && name="${name}.exe"
	echo "building ${out}/${name}"
	GOOS="$os" GOARCH="$arch" CGO_ENABLED=0 go build -o "${out}/${name}" ./cmd/ffmpai
done

echo "done — binaries are in ./${out}"
