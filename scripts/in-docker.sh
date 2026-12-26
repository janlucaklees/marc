#!/usr/bin/env bash
# Runs a command in the project's Docker image, as the current user.
set -euo pipefail

image=$(docker build --quiet - <Dockerfile)
exec docker run --rm \
	--user "$(id -u):$(id -g)" \
	--volume "$PWD:/app" \
	--env GOCACHE=/app/.cache/build \
	--env GOMODCACHE=/app/.cache/modules \
	--env GOFLAGS=-modcacherw \
	--env CGO_ENABLED=0 \
	--env GOOS --env GOARCH \
	"$image" "$@"
