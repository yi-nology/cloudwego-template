#!/bin/bash
set -euo pipefail
RUN_NAME=hertz_service
mkdir -p output/bin
cp scripts/* output/
chmod +x output/bootstrap.sh
go build -o output/bin/${RUN_NAME} ./cmd/server