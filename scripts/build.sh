#!/bin/bash
set -e

cd "$(dirname "$0")/.."

echo "Proto 컴파일 중..."
protoc \
  --go_out=. --go_opt=paths=source_relative \
  --go-grpc_out=. --go-grpc_opt=paths=source_relative \
  proto/orion.proto

echo "의존성 정리 중..."
go mod tidy

echo "서버 빌드 중..."
go build -o bin/orion-server ./server

echo "에이전트 빌드 중..."
go build -o bin/orion-agent ./agent

echo "빌드 완료: bin/orion-server, bin/orion-agent"
