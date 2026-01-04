package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"os/exec"
	"time"

	pb "orion-prototype/proto"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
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

func main() {
	// 서버 연결
	conn, err := grpc.NewClient(
		"localhost:50051",
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatalf("gRPC 클라이언트 생성 실패: %v", err)
	}
	defer conn.Close()

	client := pb.NewScriptRunnerClient(conn)
	stream, err := client.StreamScripts(context.Background())
	if err != nil {
		log.Fatalf("양방향 스트림 생성 실패: %v", err)
	}

	log.Println("서버 연결 성공")

	// 수신 및 실행 루프
	for {
		request, err := stream.Recv()
		if err != nil {
			log.Fatalf("스크립트 수신 오류: %v", err)
		}

		log.Printf("\n스크립트 수신: %s", request.ScriptId)
		log.Printf("실행 중...\n")

		// bash 실행
		cmd := exec.Command("/bin/bash", "-c", request.Content)
		output, execErr := cmd.CombinedOutput()

		result := &pb.ScriptResult{
			ScriptId: request.ScriptId,
			Output:   string(output),
		}

		if execErr != nil {
			var exitErr *exec.ExitError
			if errors.As(execErr, &exitErr) {
				result.ExitCode = int32(exitErr.ExitCode())
			}
			result.Error = execErr.Error()
		}

		// JSON 형식으로 결과 로깅
		resultJSON := ResultJSON{
			ScriptID:  result.ScriptId,
			Timestamp: time.Now().Format(time.RFC3339),
			ExitCode:  result.ExitCode,
			Success:   result.ExitCode == 0 && result.Error == "",
			Output:    result.Output,
			Error:     result.Error,
		}
		jsonBytes, _ := json.MarshalIndent(resultJSON, "", "  ")
		log.Printf("실행 결과:\n%s", string(jsonBytes))

		// 결과 전송
		if sendErr := stream.Send(result); sendErr != nil {
			log.Printf("결과 전송 실패: %v", sendErr)
		}
		log.Println("결과 전송 완료")
	}
}
