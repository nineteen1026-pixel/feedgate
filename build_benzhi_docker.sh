#!/usr/bin/env bash
# build_benzhi_docker.sh —— benzhi 三件套之一
# 用法：./build_benzhi_docker.sh <镜像名> <平台>
#   ./build_benzhi_docker.sh benzhi-feedgate linux/arm64
#   ./build_benzhi_docker.sh benzhi-feedgate linux/amd64
set -euo pipefail

IMG="${1:?用法: ./build_benzhi_docker.sh <镜像名> <平台，如 linux/arm64>}"
PLATFORM="${2:?用法: ./build_benzhi_docker.sh <镜像名> <平台，如 linux/arm64>}"

grep -qE '^go 1\.22$' go.mod || { echo "go.mod 缺少 'go 1.22'" >&2; exit 1; }
grep -q  '^toolchain '  go.mod && { echo "go.mod 不得含 toolchain 指令" >&2; exit 1; }

echo "构建 $IMG ($PLATFORM)"
docker buildx build --platform "$PLATFORM" --load -t "$IMG" -f benzhi.Dockerfile .
echo "built  $IMG ($PLATFORM)"
echo "验证：docker run --rm --platform $PLATFORM $IMG bash -c 'go build ./... && go test ./... && echo CONTAINER_OK'"
