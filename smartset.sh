#!/usr/bin/env bash
set -euo pipefail

# === 基础设置 ===
ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BACKEND_DIR="$ROOT_DIR/backend"
FRONTEND_DIR="$ROOT_DIR/frontend"

LOG_DIR="$ROOT_DIR/logs"
PID_DIR="$ROOT_DIR/run"
BACKEND_LOG="$LOG_DIR/backend.out.log"
BACKEND_ERR="$LOG_DIR/backend.err.log"
FRONTEND_LOG="$LOG_DIR/frontend.out.log"
FRONTEND_ERR="$LOG_DIR/frontend.err.log"
BACKEND_PID="$PID_DIR/backend.pid"
FRONTEND_PID="$PID_DIR/frontend.pid"

# 如需自定义端口/环境，在这里导出：
# export PORT=8080
# export NODE_ENV=development

mkdir -p "$LOG_DIR" "$PID_DIR"

# === 通用函数 ===
is_running() {
  # $1: pid file path
  local pidfile="$1"
  if [[ -f "$pidfile" ]]; then
    local pid
    pid="$(cat "$pidfile" 2>/dev/null || true)"
    if [[ -n "${pid:-}" ]] && ps -p "$pid" > /dev/null 2>&1; then
      return 0  # running
    fi
  fi
  return 1
}

start_backend() {
  if is_running "$BACKEND_PID"; then
    echo "后端已在运行 (PID $(cat "$BACKEND_PID")). 跳过启动。"
    return 0
  fi
  echo "启动后端：go run ./cmd"
  cd "$BACKEND_DIR"
  # 将 stdout/stderr 分别写入日志，后台运行
  nohup bash -lc 'go run ./cmd' \
    >> "$BACKEND_LOG" 2>> "$BACKEND_ERR" &
  echo $! > "$BACKEND_PID"
  cd "$ROOT_DIR"
  sleep 1
  if is_running "$BACKEND_PID"; then
    echo "后端启动成功。PID $(cat "$BACKEND_PID")，日志：$BACKEND_LOG / $BACKEND_ERR"
  else
    echo "后端启动失败，请检查日志：$BACKEND_ERR"
    exit 1
  fi
}

start_frontend() {
  if is_running "$FRONTEND_PID"; then
    echo "前端已在运行 (PID $(cat "$FRONTEND_PID")). 跳过启动。"
    return 0
  fi
  echo "启动前端：npm run serve"
  cd "$FRONTEND_DIR"
  # 建议优先使用本地包管理器脚本环境（bash -lc 以加载 nvm 等环境）
  nohup bash -lc 'npm run serve' \
    >> "$FRONTEND_LOG" 2>> "$FRONTEND_ERR" &
  echo $! > "$FRONTEND_PID"
  cd "$ROOT_DIR"
  sleep 1
  if is_running "$FRONTEND_PID"; then
    echo "前端启动成功。PID $(cat "$FRONTEND_PID")，日志：$FRONTEND_LOG / $FRONTEND_ERR"
  else
    echo "前端启动失败，请检查日志：$FRONTEND_ERR"
    exit 1
  fi
}

stop_one() {
  # $1: name (backend|frontend), $2: pidfile
  local name="$1" pidfile="$2"
  if is_running "$pidfile"; then
    local pid
    pid="$(cat "$pidfile")"
    echo "停止 ${name} (PID ${pid}) ..."
    # 优雅停止
    kill "$pid" 2>/dev/null || true
    # 最多等 8s
    for i in {1..8}; do
      if ! ps -p "$pid" > /dev/null 2>&1; then
        break
      fi
      sleep 1
    done
    # 如还在，强制杀
    if ps -p "$pid" > /dev/null 2>&1; then
      echo "${name} 未及时退出，发送 SIGKILL"
      kill -9 "$pid" 2>/dev/null || true
    fi
    rm -f "$pidfile"
    echo "${name} 已停止。"
  else
    echo "${name} 未在运行。"
    rm -f "$pidfile" 2>/dev/null || true
  fi
}

status_one() {
  # $1: name, $2: pidfile, $3: log(out), $4: log(err)
  local name="$1" pidfile="$2" outlog="$3" errlog="$4"
  if is_running "$pidfile"; then
    echo "[RUNNING] ${name} PID $(cat "$pidfile") | logs: ${outlog} / ${errlog}"
  else
    echo "[STOPPED] ${name} | logs: ${outlog} / ${errlog}"
  fi
}

logs_follow() {
  echo "按 Ctrl+C 退出日志跟随"
  touch "$BACKEND_LOG" "$BACKEND_ERR" "$FRONTEND_LOG" "$FRONTEND_ERR"
  tail -n 100 -F "$BACKEND_LOG" "$BACKEND_ERR" "$FRONTEND_LOG" "$FRONTEND_ERR"
}

start_all() {
  start_backend
  start_frontend
}

stop_all() {
  stop_one "backend"  "$BACKEND_PID"
  stop_one "frontend" "$FRONTEND_PID"
}

restart_all() {
  stop_all
  echo "==> 重新启动所有服务 ..."
  start_all
}

print_help() {
  cat <<EOF
用法: $0 {start|stop|restart|status|logs}

  start     后台启动后端与前端（若已运行则跳过）
  stop      停止后端与前端
  restart   重启后端与前端（先停再启）
  status    查看运行状态与日志路径
  logs      跟随查看四个日志文件 (tail -F)

备注：
- 后端命令：在 backend/ 执行 'go run ./cmd'
- 前端命令：在 frontend/ 执行 'npm run serve'
- 日志目录：$LOG_DIR
- PID 目录：$PID_DIR
EOF
}

cmd="${1:-help}"
case "$cmd" in
  start)   start_all ;;
  stop)    stop_all ;;
  restart) restart_all ;;
  status)  status_one "backend" "$BACKEND_PID" "$BACKEND_LOG" "$BACKEND_ERR"
           status_one "frontend" "$FRONTEND_PID" "$FRONTEND_LOG" "$FRONTEND_ERR" ;;
  logs)    logs_follow ;;
  help|*)  print_help ;;
esac
