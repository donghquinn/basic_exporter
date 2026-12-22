#!/bin/sh
set -eu

GOOS=linux GOARCH=amd64 go build -o basic_exporter ./cmd
