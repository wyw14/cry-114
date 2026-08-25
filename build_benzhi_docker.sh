#!/usr/bin/env sh
set -eu
docker build -f benzhi.Dockerfile -t castflow:local .
