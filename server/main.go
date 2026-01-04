package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net"
	"sync"
	"time"

	pb "orion-prototype/proto"

	"github.com/robfig/cron/v3"
	"google.golang.org/grpc"
)

// ResultJSON 공통 결과 형식
type ResultJSON struct {
	ScriptID  string `json:"script_id"`
	Timestamp string `json:"timestamp"`
	ExitCode  int32  `json:"exit_code"`
	Success   bool   `json:"success"`
	Output    string `json:"output"`
	Error     string `json:"error,omitempty"`
}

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

	// 스크립트 정의 (macOS/Linux 공통)
	script := Script{
		ID:       "hello-world",
		Content:  "echo 'Hello World from Orion!'; date; hostname",
		Schedule: "*/1 * * * *",
	}

	// Cron 등록
	s.cron.AddFunc(script.Schedule, func() {
		log.Printf("[%s] 실행", script.ID)
		s.broadcastScript(&pb.ScriptRequest{
			ScriptId: script.ID,
			Content:  script.Content,
		})
	})

	s.cron.Start()
	log.Printf("스크립트 등록: %s (%s)", script.ID, script.Schedule)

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
	log.Printf("%d개 에이전트에게 전송", count)
}

func (s *server) StreamScripts(stream pb.ScriptRunner_StreamScriptsServer) error {
	agentID := fmt.Sprintf("agent-%d", time.Now().Unix())
	log.Printf("에이전트 연결: %s", agentID)

	s.agents.Store(agentID, stream)
	defer s.agents.Delete(agentID)

	// 연결 즉시 테스트 스크립트 전송 (macOS/Linux 공통)
	go func() {
		time.Sleep(1 * time.Second)
		log.Printf("[%s] 초기 테스트 스크립트 전송", agentID)
		if err := stream.Send(&pb.ScriptRequest{
			ScriptId: "initial-test",
			Content:  "echo 'Hello World from Orion!'; date; hostname",
		}); err != nil {
			log.Printf("초기 스크립트 전송 오류: %v", err)
		}
	}()

	// 결과 수신
	for {
		result, err := stream.Recv()
		if err != nil {
			log.Printf("에이전트 %s 결과 수신 오류: %v", agentID, err)
			return fmt.Errorf("agent %s recv error: %w", agentID, err)
		}

		// JSON 형식으로 결과 출력
		resultJSON := ResultJSON{
			ScriptID:  result.ScriptId,
			Timestamp: time.Now().Format(time.RFC3339),
			ExitCode:  result.ExitCode,
			Success:   result.ExitCode == 0 && result.Error == "",
			Output:    result.Output,
			Error:     result.Error,
		}

		jsonBytes, _ := json.MarshalIndent(resultJSON, "", "  ")
		log.Printf("\n[%s] 결과:\n%s", agentID, string(jsonBytes))
	}
}

func main() {
	srv := newServer()

	lis, err := net.Listen("tcp", ":50051")
	if err != nil {
		log.Fatalf("listen 실패: %v", err)
	}

	grpcServer := grpc.NewServer()
	pb.RegisterScriptRunnerServer(grpcServer, srv)

	log.Println("서버 시작: localhost:50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("serve 실패: %v", err)
	}
}
