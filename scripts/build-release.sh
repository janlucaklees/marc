#!/usr/bin/env bash
# Builds the archives a release offers for download, into dist/.
set -euo pipefail

rm -rf dist
mkdir -p dist
for platform in linux/amd64 linux/arm64 darwin/amd64 darwin/arm64; do
	os=${platform%/*}
	arch=${platform#*/}
	name="marc_${os}_${arch}"
	GOOS=$os GOARCH=$arch scripts/in-docker.sh \
		go build -trimpath -buildvcs=false -ldflags='-s -w' -o "dist/$name/marc" ./cmd/marc
	cp README.md LICENSE "dist/$name/"
	tar -C "dist/$name" -czf "dist/$name.tar.gz" .
	rm -r "dist/${name:?}"
done
(cd dist && sha256sum -- *.tar.gz >checksums.txt)
