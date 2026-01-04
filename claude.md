# 🌟 Orion Prototype - MVP 가이드

## 프로젝트 소개

**Orion Prototype**: 최소한의 분산 모니터링 시스템

> 220라인 코드로 만드는 gRPC 기반 스크립트 실행 시스템

**핵심:**
- gRPC 양방향 스트리밍
- Cron 기반 스케줄링
- Go로 작성된 서버 & 에이전트

## MVP 구성

### 아키텍처

```
┌─────────────────┐         gRPC          ┌─────────────────┐
│  Orion Server   │ ◄──────────────────► │  Orion Agent    │
│                 │   양방향 스트리밍      │                 │
│  Cron 스케줄러   │                       │  Bash 실행기    │
└─────────────────┘                       └─────────────────┘
```

### 3단계 구현

#### Step 1: Proto 정의

```protobuf
syntax = "proto3";
package orion;

service ScriptRunner {
  rpc StreamScripts(stream ScriptResult) 
      returns (stream ScriptRequest) {}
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

#### Step 2: 서버 (Cron 스케줄러)

```go
package main

import (
	"fmt"
	"log"
	"net"
	"sync"

	pb "orion-mvp/proto"
	"github.com/robfig/cron/v3"
	"google.golang.org/grpc"
)

type Script struct {
	ID       string
	Content  string
	Schedule string
}

type server struct {
	pb.UnimplementedScriptRunnerServer
	agents sync.Map
	cron   *cron.Cron
}

func newServer() *server {
	s := &server{
		cron: cron.New(),
	}
	
	// 스크립트 정의
	script := Script{
		ID:       "hello-world",
		Content:  "echo 'Hello World from Orion! 🌟'\ndate\nhostname",
		Schedule: "*/5 * * * *", // 5분마다
	}
	
	// Cron 등록
	s.cron.AddFunc(script.Schedule, func() {
		log.Printf("⏰ [%s] 실행", script.ID)
		s.broadcastScript(&pb.ScriptRequest{
			ScriptId: script.ID,
			Content:  script.Content,
		})
	})
	
	s.cron.Start()
	log.Printf("✅ 스크립트 등록: %s (%s)", script.ID, script.Schedule)
	
	return s
}

func (s *server) broadcastScript(script *pb.ScriptRequest) {
	count := 0
	s.agents.Range(func(key, value interface{}) bool {
		stream := value.(pb.ScriptRunner_StreamScriptsServer)
		if err := stream.Send(script); err != nil {
			s.agents.Delete(key)
		} else {
			count++
		}
		return true
	})
	log.Printf("📤 %d개 에이전트에게 전송", count)
}

func (s *server) StreamScripts(stream pb.ScriptRunner_StreamScriptsServer) error {
	agentID := fmt.Sprintf("agent-%d", time.Now().Unix())
	log.Printf("✅ 에이전트 연결: %s", agentID)
	
	s.agents.Store(agentID, stream)
	defer s.agents.Delete(agentID)
	
	// 결과 수신
	for {
		result, err := stream.Recv()
		if err != nil {
			return err
		}
		
		log.Printf("\n📊 [%s] 결과:", agentID)
		log.Printf("  Script: %s", result.ScriptId)
		log.Printf("  Exit: %d", result.ExitCode)
		log.Printf("  Output:\n%s", result.Output)
	}
}

func main() {
	srv := newServer()
	
	lis, _ := net.Listen("tcp", ":50051")
	grpcServer := grpc.NewServer()
	pb.RegisterScriptRunnerServer(grpcServer, srv)
	
	log.Println("🚀 서버 시작: localhost:50051")
	grpcServer.Serve(lis)
}
```

#### Step 3: 에이전트

```go
package main

import (
	"context"
	"log"
	"os/exec"

	pb "orion-mvp/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 서버 연결
	conn, _ := grpc.Dial(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	defer conn.Close()
	
	client := pb.NewScriptRunnerClient(conn)
	stream, _ := client.StreamScripts(context.Background())
	
	log.Println("✅ 서버 연결 성공")
	
	// 수신 및 실행 루프
	for {
		request, err := stream.Recv()
		if err != nil {
			log.Fatal(err)
		}
		
		log.Printf("\n📥 스크립트 수신: %s", request.ScriptId)
		log.Printf("실행 중...\n")
		
		// bash 실행
		cmd := exec.Command("/bin/bash", "-c", request.Content)
		output, err := cmd.CombinedOutput()
		
		result := &pb.ScriptResult{
			ScriptId: request.ScriptId,
			Output:   string(output),
		}
		
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				result.ExitCode = int32(exitErr.ExitCode())
			}
			result.Error = err.Error()
		}
		
		// 결과 전송
		stream.Send(result)
		log.Println("✅ 결과 전송 완료")
	}
}
```

## Cron 스케줄링

### 스크립트별 개별 주기 설정

```go
// 여러 스크립트 정의
scripts := []Script{
	{
		ID:       "hello-world",
		Content:  "echo 'Hello World! 🌟'\ndate",
		Schedule: "*/5 * * * *",  // 5분마다
	},
}

// 각각 Cron 등록
for _, script := range scripts {
	sc := script // 클로저 문제 방지
	
	s.cron.AddFunc(sc.Schedule, func() {
		log.Printf("⏰ [%s] 실행", sc.ID)
		s.broadcastScript(&pb.ScriptRequest{
			ScriptId: sc.ID,
			Content:  sc.Content,
		})
	})
	
	log.Printf("✅ [%s] 등록: %s", sc.ID, sc.Schedule)
}
```

### Cron 표현식

```
*/5 * * * *  → 5분마다
*/10 * * * * → 10분마다
0 * * * *    → 매시간
0 9 * * *    → 매일 9시
```

**형식:**
```
* * * * *
│ │ │ │ │
│ │ │ │ └─ 요일 (0-6)
│ │ │ └─── 월 (1-12)
│ │ └───── 일 (1-31)
│ └─────── 시간 (0-23)
└───────── 분 (0-59)
```

## 빠른 시작

### 1. 의존성 설치

```bash
# Cron 라이브러리
go get github.com/robfig/cron/v3

# gRPC
go get google.golang.org/grpc
go get google.golang.org/protobuf
```

### 2. Proto 컴파일

```bash
protoc \
  --go_out=. \
  --go_opt=paths=source_relative \
  --go-grpc_out=. \
  --go-grpc_opt=paths=source_relative \
  proto/orion.proto
```

### 3. 빌드

```bash
go build -o bin/orion-server ./server
go build -o bin/orion-agent ./agent
```

### 4. 실행

```bash
# 터미널 1
./bin/orion-server

# 터미널 2
./bin/orion-agent
```

## 예상 출력

**서버:**
```
✅ 스크립트 등록: hello-world (*/5 * * * *)
🚀 서버 시작: localhost:50051
✅ 에이전트 연결: agent-1704340800

⏰ [hello-world] 실행
📤 1개 에이전트에게 전송

📊 [agent-1704340800] 결과:
  Script: hello-world
  Exit: 0
  Output:
Hello World from Orion! 🌟
Sun Jan  4 15:00:00 KST 2026
my-hostname
```

**에이전트:**
```
✅ 서버 연결 성공

📥 스크립트 수신: hello-world
실행 중...

✅ 결과 전송 완료
```

## 파일 구조

```
orion-prototype/
├── proto/
│   ├── orion.proto
│   ├── orion.pb.go        (생성됨)
│   └── orion_grpc.pb.go   (생성됨)
├── server/
│   └── main.go
├── agent/
│   └── main.go
├── go.mod
└── README.md
```

## 다음 단계

### MVP 완료 ✅
- [x] gRPC 통신
- [x] Cron 스케줄링
- [x] Hello World 스크립트


---

**Orion Prototype MVP**  
*Simple. Powerful. Scheduled.* 🌟