# The tools marc is built and tested with. It runs nothing: `scripts/in-docker.sh`
# mounts the checkout into it.
FROM golang:1.26-trixie
RUN apt-get update \
	&& apt-get install --yes --no-install-recommends chromium pandoc poppler-utils fonts-dejavu-core \
	&& rm -rf /var/lib/apt/lists/*
ENV HOME=/tmp
WORKDIR /app
