#!/usr/bin/env bash

CGO_ENABLED=0 GOARCH=amd64 GOOS=windows go build -ldflags -w  -o ./build/mock-runner.exe ./cmd/start.go
