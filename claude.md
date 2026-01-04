# Orion Prototype - MVP 가이드

## 프로젝트 소개

**Orion Prototype**: gRPC 기반 분산 스크립트 실행 시스템

## 아키텍처

```
┌─────────────────┐         gRPC          ┌─────────────────┐
│  Orion Server   │ ◄──────────────────► │  Orion Agent    │
│                 │   양방향 스트리밍      │                 │
│  Cron 스케줄러   │                       │  Bash 실행기    │
└─────────────────┘                       └─────────────────┘
```

## Proto 정의

```protobuf
syntax = "proto3";
package orion;

option go_package = "orion-prototype/proto";

service ScriptRunner {
  rpc StreamScripts(stream ScriptResult) returns (stream ScriptRequest) {}
}

message ScriptRequest {
  string script_id = 1;
  string content = 2;
}

message ScriptResult {
  string script_id = 1;
  string output = 2;
  int32 exit_code = 3;
  string error = 4;
}
```

## 결과 JSON 형식

```json
{
  "script_id": "hello-world",
  "timestamp": "2026-01-04T23:20:21+09:00",
  "exit_code": 0,
  "success": true,
  "output": "Hello World from Orion!\n...",
  "error": ""
}
```

## Cron 표현식

```
*/1 * * * *  → 1분마다
*/5 * * * *  → 5분마다
0 * * * *    → 매시간
0 9 * * *    → 매일 9시
```

## 빠른 시작

```bash
# 빌드
./scripts/build.sh

# 실행 (터미널 2개)
./scripts/run.sh server
./scripts/run.sh agent
```

## 파일 구조

```
orion-prototype/
├── proto/
│   ├── orion.proto
│   ├── orion.pb.go
│   └── orion_grpc.pb.go
├── server/
│   └── main.go
├── agent/
│   └── main.go
├── scripts/
│   ├── build.sh
│   └── run.sh
├── go.mod
├── go.sum
└── README.md
```

## MVP 완료

- [x] gRPC 양방향 스트리밍
- [x] Cron 스케줄링
- [x] Bash 스크립트 실행
- [x] JSON 결과 로깅
- [x] 빌드/실행 스크립트
