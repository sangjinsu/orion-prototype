# Orion Prototype

gRPC 기반 분산 스크립트 실행 시스템

```
Server (Cron) ◄──── gRPC Stream ────► Agent (Bash)
```

## 빠른 시작

```bash
# 빌드
./scripts/build.sh

# 실행
./scripts/run.sh server  # 터미널 1
./scripts/run.sh agent   # 터미널 2
```

## 구조

```
proto/   - gRPC 서비스 정의
server/  - Cron 스케줄러 + gRPC 서버
agent/   - Bash 실행기 + gRPC 클라이언트
scripts/ - 빌드/실행 스크립트
```
