#!/usr/bin/env bash
set -euo pipefail
version=$(sed -n 's/^pkgver=//p' PKGBUILD)
[[ $version =~ ^0\.[34]\.[0-9]+$ ]]
if [[ ${GITHUB_REF_TYPE:-} == tag ]]; then
  test "$GITHUB_REF_NAME" = "v$version"
fi
commit=$(git rev-parse HEAD)
meta=github.com/yafuzzer/yafuzzer-cli/internal/version
out=$(mktemp -d)
trap 'rm -rf "$out"' EXIT
files=()
for arch in amd64 arm64; do
  name="yaf-$version-linux-$arch"
  mkdir "$out/$name"
  GOOS=linux GOARCH=$arch CGO_ENABLED=0 go build -mod=readonly -trimpath \
    -ldflags "-X $meta.Version=$version -X $meta.Commit=$commit" \
    -o "$out/$name/yaf" ./cmd/yaf
  cp README.md "$out/$name/"
  tar -C "$out" -czf "$name.tar.gz" "$name"
  files+=("$name.tar.gz")
done
sha256sum "${files[@]}" > SHA256SUMS
sha256sum -c SHA256SUMS
