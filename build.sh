#!/bin/bash
set -x

hash=$(git rev-parse --short HEAD)

CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -a -installsuffix cgo -ldflags '-extldflags "-static" -s -w' -o build/photoframe photoframe.go
docker build . -t photoframe:$hash
docker image save photoframe:$hash > build/photoframe-$hash.tar