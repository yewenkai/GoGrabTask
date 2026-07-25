#!/bin/sh
set -eu

script_dir=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
project_dir=$(CDPATH= cd -- "$script_dir/.." && pwd)
output_path=${OUTPUT_PATH:-"$project_dir/bin/gograbtask"}
version=${VERSION:-dev}
commit=${COMMIT:-unknown}

if command -v git >/dev/null 2>&1 && git -C "$project_dir" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    version=${VERSION:-$(git -C "$project_dir" describe --tags --always --dirty)}
    commit=${COMMIT:-$(git -C "$project_dir" rev-parse --short=12 HEAD)}
fi
build_time=${BUILD_TIME:-$(date -u '+%Y-%m-%dT%H:%M:%SZ')}

command -v go >/dev/null 2>&1 || {
    echo "Go is required to build GoGrabTask." >&2
    exit 1
}
command -v npm >/dev/null 2>&1 || {
    echo "Node.js and npm are required to build the embedded web UI." >&2
    exit 1
}

cd "$project_dir/web"
npm ci
npm run build

cd "$project_dir"
mkdir -p "$(dirname -- "$output_path")"
ldflags="-s -w \
-X github.com/gograbtask/gograbtask/internal/buildinfo.Version=$version \
-X github.com/gograbtask/gograbtask/internal/buildinfo.Commit=$commit \
-X github.com/gograbtask/gograbtask/internal/buildinfo.BuildTime=$build_time"
CGO_ENABLED=${CGO_ENABLED:-0} go build \
    -trimpath \
    -ldflags "$ldflags" \
    -o "$output_path" \
    ./cmd/server

echo "Built $output_path"
echo "Version: $version"
echo "Commit: $commit"
echo "Build time: $build_time"
