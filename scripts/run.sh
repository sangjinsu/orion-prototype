#!/bin/bash
set -e

cd "$(dirname "$0")/.."

case "${1:-all}" in
  server)
    echo "서버 실행 중..."
    ./bin/orion-server
    ;;
  agent)
    echo "에이전트 실행 중..."
    ./bin/orion-agent
    ;;
  all)
    echo "서버 실행 중 (백그라운드)..."
    ./bin/orion-server &
    SERVER_PID=$!
    sleep 1

    echo "에이전트 실행 중..."
    ./bin/orion-agent &
    AGENT_PID=$!

    trap "kill $SERVER_PID $AGENT_PID 2>/dev/null" EXIT
    wait
    ;;
  *)
    echo "사용법: $0 [server|agent|all]"
    exit 1
    ;;
esac
