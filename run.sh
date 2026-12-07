#!/usr/bin/env bash
# 英语时态训练 —— 开发 / 构建 / 测试工具箱。
#
#   跑整个项目不在这里：用 bash start.sh（构建 + 后端 + 托管页面一条命令）。
#
#   bash run.sh dev              开发服务器 http://127.0.0.1:5174（/api 代理到 8787）
#   bash run.sh build            类型检查 + 打包到 web/dist
#   bash run.sh preview          预览构建产物（vite preview，4173）
#   bash run.sh serve            只静态托管 web/dist（8099，题库拿不到，页面会提示启动后端）
#   bash run.sh test             冒烟测试（自动起后端 + 浏览器）
#   bash run.sh server-build     交叉编译 Windows 版后端到 backend/bin/tt-server.exe
#   bash run.sh typecheck        只做类型检查
#   bash run.sh install          只装依赖
#
# 跑在哪：
#   dev / build / preview / serve / typecheck / install / server-build 必须在 Linux 里跑
#   （node_modules 是 Linux 版，esbuild 带平台二进制）。在 Windows 的 Git Bash 里敲
#   这些命令，脚本会自动转发进 WSL，不用手动切终端。
#   test 反过来必须在 Windows 侧跑：它要开 Edge 并连 CDP 端口，WSL 的 NAT 网络够不着。
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
WEB="$ROOT/web"
PORT=${PORT:-5174}
API_PORT=${API_PORT:-8787}
PREVIEW_PORT=${PREVIEW_PORT:-4173}
SERVE_PORT=${SERVE_PORT:-8099}

CMD_NAME=${1:-help}
if [ $# -gt 0 ]; then shift; fi

# ---------- 输出 ----------
if [ -t 1 ]; then
  C_DIM=$'\033[2m'; C_CYAN=$'\033[36m'; C_GREEN=$'\033[32m'; C_YELLOW=$'\033[33m'; C_RED=$'\033[31m'; C_OFF=$'\033[0m'
else
  C_DIM=''; C_CYAN=''; C_GREEN=''; C_YELLOW=''; C_RED=''; C_OFF=''
fi
say()  { printf '%s→ %s%s\n' "$C_CYAN" "$*" "$C_OFF"; }
ok()   { printf '%s✓ %s%s\n' "$C_GREEN" "$*" "$C_OFF"; }
warn() { printf '%s! %s%s\n' "$C_YELLOW" "$*" "$C_OFF"; }
die()  { printf '%s✗ %s%s\n' "$C_RED" "$*" "$C_OFF" >&2; exit 1; }

usage() {
  cat <<'EOF'
用法：bash run.sh <命令>

  dev              开发服务器 http://127.0.0.1:5174（/api 代理到 8787）
  build            类型检查 + 打包到 web/dist
  preview          预览构建产物（vite preview，4173）
  serve            只静态托管 web/dist（8099；题库拿不到，页面会提示启动后端）
  test             冒烟测试（自动起后端 + 浏览器）
  server-build     交叉编译 Windows 版后端（backend/bin/tt-server.exe）
  typecheck        只做类型检查
  install          只装依赖

跑整个项目（构建 + 后端 + 页面）用另一个入口：bash start.sh

环境变量：PORT=5174  API_PORT=8787  PREVIEW_PORT=4173  SERVE_PORT=8099

跑在哪：dev/build/preview/serve/typecheck/install/server-build 在 WSL 里跑（Git Bash 里敲会
自动转发）；test 在 Windows 侧跑（要开 Edge 连 CDP，WSL 网络够不着）。
EOF
}

# ---------- 环境探测 ----------
is_wsl() {
  [ -n "${WSL_DISTRO_NAME:-}" ] && return 0
  [ -r /proc/version ] && grep -qiE 'microsoft|WSL' /proc/version 2>/dev/null && return 0
  return 1
}

is_windows_shell() {
  case "$(uname -s 2>/dev/null)" in
    MINGW* | MSYS* | CYGWIN*) return 0 ;;
  esac
  return 1
}

# help 和 test 不需要转发：前者是纯文本，后者必须在 Windows 侧。
skip_forward=0
case "$CMD_NAME" in
  help | -h | --help | test) skip_forward=1 ;;
esac

if ! is_wsl && [ "$skip_forward" = 0 ] && command -v wsl.exe >/dev/null 2>&1; then
  win_dir=$(cygpath -w "$ROOT" 2>/dev/null || printf '%s' "$ROOT")
  quoted=''
  for a in "$@"; do quoted="$quoted $(printf '%q' "$a")"; done
  envs=''
  [ -n "${PORT:-}" ] && envs="$envs PORT=$(printf '%q' "$PORT")"
  [ -n "${API_PORT:-}" ] && envs="$envs API_PORT=$(printf '%q' "$API_PORT")"
  say '转发到 WSL 执行（Windows 原生跑不了 Linux 版 node_modules）'
  set +e
  # 顺手滤掉 wsl.exe 每次都会念的「localhost 代理未镜像」提示，跟本任务无关
  WSL_UTF8=1 wsl.exe --cd "$win_dir" -- bash -lc "RUN_SH_FORWARDED=1${envs} bash ./run.sh $CMD_NAME${quoted}" \
    2> >(grep -v 'localhost 代理配置' >&2)
  code=$?
  set -e
  exit "$code"
fi

# ---------- 工具 ----------
need_node() {
  command -v node >/dev/null 2>&1 || die '找不到 node。先装 Node 20+（WSL 内推荐 nvm）'
  command -v npm >/dev/null 2>&1 || die '找不到 npm'
}

need_go() {
  command -v go >/dev/null 2>&1 || die '找不到 go。后端需要 Go 1.22+'
}

PY=''
need_python() {
  PY=$(command -v python3 || command -v python || true)
  [ -n "$PY" ] || die '找不到 python3'
}

ensure_deps() {
  need_node
  if [ ! -d "$WEB/node_modules" ]; then
    say '首次运行：安装依赖（约半分钟）'
    ( cd "$WEB" && npm install --no-fund --no-audit )
    ok '依赖装好了'
  fi
}

port_busy() {
  node -e '
    const net = require("net");
    const s = net.connect(Number(process.argv[1]), "127.0.0.1");
    s.on("connect", () => { s.destroy(); process.exit(0) });
    s.on("error", () => process.exit(1));
    setTimeout(() => process.exit(1), 800);
  ' "$1" 2>/dev/null
}

wait_http() {
  local url=$1 i=0
  while [ "$i" -lt 80 ]; do
    if command -v curl >/dev/null 2>&1; then
      curl -fsS -m 1 -o /dev/null "$url" 2>/dev/null && return 0
    else
      node -e 'fetch(process.argv[1]).then(r=>process.exit(r.ok?0:1)).catch(()=>process.exit(1))' "$url" 2>/dev/null && return 0
    fi
    i=$((i + 1))
    sleep 0.25
  done
  return 1
}

API_PID=''
cleanup() {
  [ -n "${API_PID:-}" ] && kill "$API_PID" 2>/dev/null || true
  [ -n "${TEST_DATA:-}" ] && rm -f "$TEST_DATA" 2>/dev/null || true
}

# ---------- 命令 ----------
cmd_dev() {
  ensure_deps
  for a in "$@"; do
    case "$a" in
      -h | --help) usage; return 0 ;;
      --api) die 'dev 不再顺带起后端。要前后端一起跑用：bash start.sh；只开前端就 bash run.sh dev' ;;
      *) die "dev 不认识参数：$a" ;;
    esac
  done
  port_busy "$PORT" && die "端口 $PORT 已被占用。换一个：PORT=5180 bash run.sh dev"
  say "开发服务器 http://127.0.0.1:$PORT （Ctrl+C 退出）"
  ( cd "$WEB" && npm run dev -- --port "$PORT" --strictPort )
}

cmd_build() {
  ensure_deps
  say '类型检查 + 构建'
  ( cd "$WEB" && npm run build )
  local size
  size=$(du -sh "$WEB/dist" 2>/dev/null | cut -f1)
  ok "构建完成：web/dist（${size:-?}）"
  say '跑起来：bash start.sh'
}

cmd_preview() {
  ensure_deps
  [ -f "$WEB/dist/index.html" ] || die '还没有 dist，先跑：bash run.sh build'
  say "预览构建产物 http://127.0.0.1:$PREVIEW_PORT"
  ( cd "$WEB" && npm run preview -- --port "$PREVIEW_PORT" --strictPort )
}

cmd_serve() {
  need_python
  [ -f "$WEB/dist/index.html" ] || die '还没有 dist，先跑：bash run.sh build'
  say "静态托管 web/dist → http://127.0.0.1:$SERVE_PORT"
  warn '只有静态文件，没有后端；题库来自 /api/bank，页面会提示启动后端'
  exec "$PY" -m http.server "$SERVE_PORT" --bind 127.0.0.1 --directory "$WEB/dist"
}

# test 必须在 Windows 侧：无头浏览器和它的 CDP 端口都在 Windows 上，WSL 走 NAT 够不着。
# 题库现在由后端提供，没有「离线态」了：测试自己起一份 Windows 版后端再跑浏览器。
cmd_test() {
  for a in "$@"; do
    case "$a" in
      -h | --help) usage; return 0 ;;
      *) die "test 不认识参数：$a（题库来自后端，已经不需要 --online）" ;;
    esac
  done
  is_wsl && die 'test 得在 Windows 侧跑（浏览器和 CDP 端口都在 Windows 上）。请在 Git Bash 里执行：bash run.sh test'

  [ -f "$WEB/dist/index.html" ] || die '还没有 dist，先跑：bash run.sh build'
  local exe="$ROOT/backend/bin/tt-server.exe"
  [ -f "$exe" ] || die '找不到 backend/bin/tt-server.exe。先跑：bash run.sh server-build'
  need_node
  [ "$(node -p 'process.versions.node.split(".")[0]')" -ge 22 ] ||
    die "测试要 node 22+（自带 WebSocket），当前 $(node -v)"

  port_busy "$API_PORT" && die "端口 $API_PORT 已被占用：API_PORT=8788 bash run.sh test"

  local origin="http://127.0.0.1:$API_PORT" win_dist win_bank
  win_dist=$(cygpath -m "$WEB/dist" 2>/dev/null || printf '%s' "$WEB/dist")
  win_bank=$(cygpath -m "$ROOT/data" 2>/dev/null || printf '%s' "$ROOT/data")
  TEST_DATA="$ROOT/backend/var/test-$$.json"
  say "启动测试后端 $origin（题库 data/，临时记录 var/test-$$.json）"
  ( cd "$ROOT/backend" && exec "$exe" -addr "127.0.0.1:$API_PORT" -data "var/test-$$.json" -web "$win_dist" -bank "$win_bank" ) &
  API_PID=$!
  trap cleanup EXIT INT TERM
  wait_http "$origin/api/bank" || die "后端没起来：$origin"

  say "冒烟测试 $origin"
  ( cd "$WEB" && node tests/ui_smoke.mjs "$origin" --online )
}

cmd_server_build() {
  need_go
  say '交叉编译 Windows 版后端 → backend/bin/tt-server.exe'
  ( cd "$ROOT/backend" && GOOS=windows GOARCH=amd64 go build -o bin/tt-server.exe ./cmd/server )
  ok '编译完成'
}

cmd_typecheck() {
  ensure_deps
  say '类型检查'
  ( cd "$WEB" && npm run typecheck )
  ok '类型没问题'
}

cmd_install() {
  need_node
  say '安装依赖（Linux 侧）'
  ( cd "$WEB" && npm install --no-fund --no-audit )
  ok '装完了'
}

# ---------- 分发 ----------
case "$CMD_NAME" in
  dev) cmd_dev "$@" ;;
  build) cmd_build "$@" ;;
  preview) cmd_preview "$@" ;;
  serve) cmd_serve "$@" ;;
  test) cmd_test "$@" ;;
  typecheck) cmd_typecheck "$@" ;;
  install) cmd_install "$@" ;;
  server-build) cmd_server_build "$@" ;;
  backend | start)
    die 'backend 已迁出：跑整个项目用 bash start.sh'
    ;;
  help | -h | --help) usage ;;
  *)
    printf '未知命令：%s\n\n' "$CMD_NAME"
    usage
    exit 2
    ;;
esac
